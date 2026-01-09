package v2

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

/*
JobChannel任务通道
*/

const (
	pending   = iota // 等待
	running          // 运行中
	completed        // 运行完成
	failed           // 运行失败
	cancelled        // 运行取消
	exception        // 异常退出
)

type ActionResult struct {
	// 这里用interface关键字是为了让属性混着方法写起来更符合Go语法
	// mu     sync.RWMutex
	Result map[string]any // 兼容多个动作的返回值

	Errors map[string]string // 如果原子任务出现异常, 可以放在这里; ActionCode作为键名
}

func NewActionResult() *ActionResult {
	return &ActionResult{
		Result: make(map[string]any),
		Errors: make(map[string]string),
	}
}

type LabeledActionResult struct {
	UUID         string       `json:"uuid"`
	ActionResult ActionResult `json:"action_result"`
}

func (ar *ActionResult) Scan(value any) error {
	return json.Unmarshal(value.([]byte), ar)
}
func (ar *ActionResult) Value() (driver.Value, error) {
	return json.Marshal(ar)
}

type StrArray []string

func (sa *StrArray) Scan(value any) error {
	return json.Unmarshal(value.([]byte), sa)
}
func (sa *StrArray) Value() (driver.Value, error) {
	return json.Marshal(sa)
}

type NecessaryPayload struct {
	// 载荷 // 作为NecessaryPayload结构体进行内嵌
	AgentId    uint
	UUID       string   `gorm:"column:uuid;unique"`                 // 任务标识, 以便前端精准更新任务状态
	ActionCode []string `gorm:"column:action_code;serializer:json"` // 任务动作码, 是一系列snake_case单词组, 异步动作分发器据此执行不同操作
	// 可以一次执行多个动作
}
type NonNecessaryPayload struct {
	// 载荷 // 作为NonNecessaryPayload结构体进行内嵌
	Intent string // 动作意图, 后端会存储动作意图到数据库中，留作备份和安全审计
	// 长时采集(估计不会支持)
	Interval float64 // 采集间隔(单位: 秒)
	Lasting  float64 // 采集持续时间(单位: 秒)
	// 通用接口预留
	SpecializedAction string   `gorm:"specialized_action"`          // 精准动作, 如GET、SET、Walk等, 如果选择这个接口那么一次只能执行一个动作
	OIDs              []string `gorm:"column:oids;serializer:json"` // OID列表(都只能给一个动作用)
}
type PortModel struct {
	// 对接数据库专用字段
	// State 任务状态, 0: 等待, 1: 运行中, 2: 运行完成, 3: 运行失败, 4: 运行取消, 5: 异常退出
	State     int          // 任务状态
	Result    ActionResult `gorm:"serializer:json;comment:任务结果"`
	CreatedAt time.Time    `gorm:"comment:任务创建时间"` // 任务创建时间
	UpdatedAt time.Time    `gorm:"comment:任务更新时间"`
}

type Job struct {
	// 上下文
	ctx     context.Context
	timeout time.Duration `gorm:"-"` // Context延迟取消时间, 默认为3秒

	NecessaryPayload `json:"necessary_payload"`

	NonNecessaryPayload `json:"non_necessary_payload"`

	PortModel `json:"model"`

	// 通道
	ResultChan chan *LabeledActionResult `gorm:"-" json:"-"` // 任务结果通道(复用主通道), 由Router层开启
}

func DefaultJob(resultChan chan *LabeledActionResult) *Job {
	return &Job{
		NecessaryPayload: NecessaryPayload{
			UUID: uuid.New().String(),
		},

		timeout: 3 * time.Second,
		NonNecessaryPayload: NonNecessaryPayload{
			Interval: 0,
		},

		ResultChan: resultChan,
		PortModel: PortModel{
			State:     pending,
			CreatedAt: time.Now(),
		},
	}
}
func (j *Job) PostInit() {
	if j.timeout <= 0 {
		j.timeout = 3 * time.Second
	}
}

// JobHubExecutor 任务队列执行器
type JobHubExecutor struct {
	// monitorCache 监视器缓存实例
	monitorCache *MonitorManager

	// 动作分发器
	dispatcher *AsyncDispatcher

	// 可用动作码
	AvailFixedCodes map[string]string
}

func NewJobHubExecutor(
	monitorCache *MonitorManager,
) *JobHubExecutor {
	exec := &JobHubExecutor{
		monitorCache:    monitorCache,
		dispatcher:      DefaultAsyncDispatcher(),
		AvailFixedCodes: make(map[string]string),
	}
	exec.dispatcher.Init()

	// 为所有ActionCode补充意图字符串
	exec.AvailFixedCodes[KSimpleInventoryDetect] = "执行基础资产发现，获取设备系统名称、描述、位置和联系人信息"
	exec.AvailFixedCodes[KCoreHealthCheck] = "执行核心健康检查，获取CPU、内存使用情况和系统运行时间"
	exec.AvailFixedCodes[KFullSystemSnapshot] = "执行全量系统快照，获取完整的系统性能指标和运行状态"
	exec.AvailFixedCodes[KStorageAndNetworkOverview] = "获取存储和网络接口概览，包括磁盘使用情况和网络接口统计信息"
	exec.AvailFixedCodes[KHeartbeat] = "执行心跳检测，验证设备连接活性"
	exec.AvailFixedCodes[KRemoteReboot] = "远程重启设备（需要设备支持相应权限）"

	return exec
}

/*
recovery

已经发现的错误如下:

2025/12/22 14:03:57 JobHubExecutor 发生异常: sync: negative WaitGroup counter
起因是wait.Add是在协程池外调用的, 而wait.Done是在协程池内调用的——如果worker累计运行次数大于协程总数, 就会把wait内部计时器扣成负数
*/
func (exec *JobHubExecutor) recovery(state *int) {
	if err := recover(); err != nil {
		log.Printf("JobHubExecutor 发生异常: %v", err)

		*state = exception
	}
}

// integratedExecute 集成执行器
//
// 包含监视器实例查找、动作映射和动作执行
/* 返回值示例:
 */
func (exec *JobHubExecutor) integratedExecute(
	job *Job,
) (result *ActionResult) {
	result = NewActionResult()

	// 防御性编程: 先判缓存管理器是否为空
	if exec.monitorCache == nil {
		log.Printf("[%v]任务执行失败: 监视器缓存实例未初始化", job.UUID)
		result.Errors["job_err"] = ErrNilMonitorCache.Error()
		return result
	}
	// 获取监视器实例
	m, err := exec.monitorCache.GetOrInitById(job.AgentId)
	if err != nil {
		log.Printf("[%v]任务执行失败: %v", job.UUID, err)
		result.Errors["job_err"] = ErrNilClient.Error()
		return result
	}

	// 防御性编程: 过滤一些剪枝情况
	switch {
	case len(job.ActionCode) == 0 && job.SpecializedAction == "":
		log.Printf("[%v]任务执行失败: 无动作码", job.UUID)
		result.Errors["job_err"] = ErrNeedActionCode.Error()
		return result
	case len(job.ActionCode) == 0 && job.SpecializedAction != "":
		log.Printf("不支持特定SNMP动作")
		result.Errors["job_err"] = ErrSpecializedActionNotImpl.Error()
		return result
	}
	// 理论上只允许出现ActionCode有动作但SpecializedAction没有动作的情况

	// 预分配键名
	for _, actionCode := range job.ActionCode {
		// 预分配键名
		result.Result[actionCode] = nil
		result.Errors[actionCode] = ""
	}
	/*
		if job.SpecializedAction != "" && len(job.ActionCode) == 0 {
				// 预分配键名
				result.Result[job.SpecializedAction] = nil
				result.Errors[job.SpecializedAction] = ""
			}
	*/

	ctx, cancel := context.WithTimeout(job.ctx, job.timeout)
	defer cancel()

	wg := sync.WaitGroup{}
	// 启动协程执行任务
	fixedFunc, _ := exec.dispatcher.GetActions(job.ActionCode)
	for k, action := range fixedFunc {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result.Result[k], err = action(ctx, m, []any{})
			if err != nil {
				result.Errors[k] = err.Error()
			}
		}()
	}

	wg.Wait()

	return result
}

func (exec *JobHubExecutor) Execute(
	job *Job,
) (statePtr *int) {
	s := job.State
	statePtr = &s
	defer exec.recovery(statePtr)

	ctx, cancel := context.WithTimeout(context.Background(), job.timeout)
	job.ctx = ctx
	defer cancel()

	for {
		select {
		// 不好模拟出任务超时的情形
		case <-ctx.Done():
			log.Printf("[%v]任务超时", job.UUID)
			*statePtr = exception
			return statePtr
		default:
			res := exec.integratedExecute(job)

			job.Result = *res
			log.Printf("[%v]任务执行完毕", job.UUID)

			*statePtr = completed
			for _, err := range job.Result.Errors { // 更新任务状态, 只要有一出错就统一视为出错
				if err != "" {
					log.Printf("[%v]任务执行失败: %v", job.UUID, err)
					*statePtr = exception
				}
			}
			select {
			case job.ResultChan <- &LabeledActionResult{
				UUID:         job.UUID,
				ActionResult: job.Result,
			}:
				log.Printf("[%v]任务结果已送入推送通道", job.UUID)
			default:
				log.Printf("[%v]任务结果无法送入推送通道, 但通常仍可持久化", job.UUID)
			}

			job.State = *statePtr
			return statePtr
		}
	}
}

type JobHubPersistor struct {
	DB *gorm.DB
}

/*
AtomicJobSave

已知错误如下:
2025/12/22 18:02:56 F:/GolangWorkspace/计网课设/backend/hubs/v2/async-job-routine-pool-hub.go:136 SQL logic error: row value misused (1)
[0.582ms] [rows:0] INSERT INTO `jobs` (`agent_id`,`uuid`,`action_code`,`intent`,`specialized_action`,`oids`,`state`,
`created_at`,`updated_at`) VALUES (4355210815823178743,"3823d8f9-7b54-47a2-87fe-d29e6cad9bf0",("�","�","�"),"","",("�",
"�","�"),0,"2025-12-22 18:02:56.076","2025-12-22 18:02:56.076")
起因是没设置好序列化器, 直接用Gorm自带的serializer就行了

2025/12/22 19:09:36 F:/GolangWorkspace/计网课设/backend/hubs/v2/async-job-routine-pool-hub.go:203 sql: Scan error on column index 3,
name "agent_id": converting driver.Value type int64 ("-8012094566228870442") to a uint: invalid syntax; sql: Scan error
on column index 3, name "agent_id": converting driver.Value type int64 ("-1043233902256209217") to a uint: invalid syntax
[1.055ms] [rows:5] SELECT * FROM `jobs` WHERE state = 0

	job-hub_test.go:181: 无法将未完成的任务重新加入任务队列: sql: Scan error on column index 3, name "agent_id": converting

driver.Value type int64 ("-8012094566228870442") to a uint: invalid syntax; sql: Scan error on column index 3, name "agent_id":
converting driver.Value type int64 ("-1043233902256209217") to a uint: invalid syntax

2025/12/22 19:35:31 F:/GolangWorkspace/计网课设/backend/hubs/v2/async-job-routine-pool-hub.go:210
[13.051ms] [rows:1] UPDATE `jobs` SET `agent_id`=6001,`uuid`="e8f2bddf-2605-474b-abce-8c6b1cb0dcf4",`action_code`="[""cpu_stat"",""memory_stat"",""metric_stat""]",`specialized_action`="WALK",`oids`="["".1.3.6.1.2.1.1.5.0"","".1.3.6.1.2.1.1.1.0"","".1.3.6.1.2.1.1.4.0""]",`state`=2,`Result`="{}",`created_at`="2025-12-22 19:35:27.556",`updated_at`="2025-12-22 19:35:31.586" WHERE uuid = "e8f2bddf-2605-474b-abce-8c6b1cb0dcf4"
疑似ActionResult数据序列化失败, 应该是ActionResult内部字段为私有变量导致的
*/
func (persistor *JobHubPersistor) AtomicJobSave(job *Job) (err error) {
	// 持久化任务
	if persistor.DB == nil {
		log.Printf("数据库莫名其妙为空指针: %#v", persistor.DB)
		return errors.New("数据库莫名其妙为空指针")
	}

	res := persistor.DB.Table("jobs").
		Omit("interval", "lasting").
		Create(job)
	err = res.Error
	return err
}
func (persistor *JobHubPersistor) AtomicJobStateUpdate(jobUUID string, newState int) (err error) {
	// 更新任务状态
	res := persistor.DB.Table("jobs").
		Where("uuid = ?", jobUUID).
		Update("state", newState)
	err = res.Error
	return err
}
func (persistor *JobHubPersistor) AtomicJobUpdate(job *Job) (err error) {
	// 更新任务
	res := persistor.DB.Table("jobs").
		Omit("interval", "lasting").
		Where("uuid = ?", job.UUID).
		Updates(job)
	err = res.Error
	return err
}

// BatchJobSave 批量持久化任务; 管理器关闭时如果还有任务就调用这个方法来持久化任务
func (persistor *JobHubPersistor) BatchJobSave(jobs []*Job) (err error) {
	if len(jobs) == 0 {
		return
	}
	if persistor.DB == nil {
		log.Printf("数据库莫名其妙为空指针: %#v", persistor.DB)
		return
	}

	// 批量持久化任务
	res := persistor.DB.Table("jobs").
		Omit("interval", "lasting").
		CreateInBatches(jobs, 100)
	err = res.Error
	return err
}
func (persistor *JobHubPersistor) RetrieveUndoneJobs() (jobs []*Job, err error) {
	// 获取未完成任务
	res := persistor.DB.Table("jobs").
		Where("state = ? AND agent_id != 0", pending).
		Find(&jobs)
	err = res.Error
	return jobs, err
}

// JobHub 任务队列管理器
/**/
type JobHub struct {
	// 这里用了interface关键字, 只是为了让之后会出现的方法签名更加符合Go语法
	priSize   int       // 一级缓冲通道容量 // 默认为32
	PriBuffer chan *Job // 一级缓冲通道(任务通道), 直接对接动作分发器
	// 这个通道是大写字母开头, 是为了方便直接通道操作

	secSize   int       // 二级缓冲通道容量 // 默认为128
	secBuffer chan *Job // 二级缓冲通道, 一级满了会放这边; 这要是还满了, 就返回429 Too Many Requests
	// 借用一下HTTP的状态码
	// 由Controller层返回状态码

	workerSize int // 工作协程数量, 默认为16

	Executor  *JobHubExecutor
	Persistor *JobHubPersistor
	// 数据库实例, 在项目结构中, hubs层和services层都会进行repository层的一些操作
	// 但前者只负责create, 后者则直接对上层controller负责, 封装并暴露复杂的业务逻辑接口

	// Push() error // 压入任务; 方法内部启动一个协程, context延迟取消时间为0.5秒或更低, 首先尝试将任务放入一级通道, 如果放不进去就放二级通道, 再放不进去就报错

	// Listen() // 启动通道, 监听新进来的任务 // 本身不是go协程, 需要自己使用go关键字(下同)

	// Shutdown() // 管理器关闭方法; 包括关闭通道、等待所有任务执行完毕

	resSize      int                       // 结果缓冲通道容量 // 默认为128
	MasterResult chan *LabeledActionResult // 单一结果通道

	// 各个协程的退出标志
	// waitAllWorkers 用于等待所有协程执行完毕(不是等待所有任务执行完毕)
	waitAllWorkers *sync.WaitGroup // 等待所有消费者协程运行结束
	ctxListener    context.Context
	cancelListener func() // 关闭上下文用的
	poolCtx        context.Context
	poolCancel     func()
}

func DefaultJobHub() *JobHub {
	priSize := 32
	secSize := 128
	resSize := 128
	workerSize := 16

	return &JobHub{
		priSize: priSize,
		// PriBuffer: make(chan Job, priSize),

		secSize: secSize,
		// secBuffer: make(chan Job, secSize),

		resSize:    resSize,
		workerSize: workerSize,

		waitAllWorkers: &sync.WaitGroup{},

		Executor: &JobHubExecutor{
			// db: db,
		},
		Persistor: &JobHubPersistor{
			// DB: db,
		},
	}
}
func NewJobHub(priSize int, secSize int, worker int,
	db *gorm.DB, mCache *MonitorManager) *JobHub {
	return &JobHub{
		priSize: priSize,
		// PriBuffer: make(chan Job, priSize),

		secSize: secSize,
		// secBuffer: make(chan Job, secSize),
		workerSize: worker,

		waitAllWorkers: &sync.WaitGroup{},

		Executor: NewJobHubExecutor(mCache),
		Persistor: &JobHubPersistor{
			DB: db,
		},
	}
}

// Init 启动通道队列和任务协程, 但不启动监听协程
func (hub *JobHub) Init() {
	hub.PriBuffer = make(chan *Job, hub.priSize)
	hub.secBuffer = make(chan *Job, hub.secSize)

	hub.ctxListener, hub.cancelListener = context.WithCancel(context.Background())
	hub.poolCtx, hub.poolCancel = context.WithCancel(context.Background())
}
func (hub *JobHub) worker() {
	defer func() {
		hub.waitAllWorkers.Done()
	}()

	for {
		select {
		case job := <-hub.PriBuffer:
			if job == nil {
				/*
					单元测试时发现最后一个任务疑似会出现空指针异常
					这可能是因为通道关闭了……
				*/
				// log.Fatalf("任务[%#v]出现异常", job) Fatalf底层会调用exit, 导致程序退出
				// log.Printf("任务[%#v]未实例化", job)

			} else {
				// log.Printf("属于监视器[%v]的[%v]任务开始执行", job.AgentId, job.UUID)
				_ = hub.Persistor.AtomicJobStateUpdate(job.UUID, running)
				updatedState := hub.Executor.Execute(job)
				job.State = *updatedState // 更新任务对象中的状态
				// log.Printf("属于监视器[%v]的[%v]任务持久化前所存储的结果为%#v", job.AgentId, job.UUID, job.Result)
				// log.Printf("属于监视器[%v]的[%v]任务结束执行", job.AgentId, job.UUID)
				_ = hub.Persistor.AtomicJobUpdate(job) // 更新数据库
			}
		case <-hub.ctxListener.Done():
			return
		}
	}
}

// StartPool 启动任务协程池
func (hub *JobHub) StartPool() {
	// hub.waitAllWorkers.Add(hub.workerSize)
	for i := 0; i < hub.workerSize; i++ {
		go func() {
			hub.waitAllWorkers.Add(1)
			go hub.worker()
		}()
	}

}

func (hub *JobHub) PushWithoutPersist(job *Job) error {
	if job == nil {
		return ErrJobIsNil
	}

	select {
	case hub.PriBuffer <- job:
		break
	default:
		select {
		case hub.secBuffer <- job:
			// return nil
		default:
			return ErrJobBufferFull
		}
	}
	return nil
}

// Push 压入任务, 如果一二级队列都放不进去, 那么返回ErrJobBufferFull错误
func (hub *JobHub) Push(job *Job) error {
	if err := hub.PushWithoutPersist(job); err != nil {
		return err
	}

	log.Printf("尝试持久化任务")
	if err := hub.Persistor.AtomicJobSave(job); err != nil {
		log.Printf("任务持久化失败: %v", err)
		return err
	}
	log.Printf("任务持久化成功")
	return nil
}
func (hub *JobHub) PushUndoneJobs() (err error) {
	jobs, err := hub.Persistor.RetrieveUndoneJobs()
	if err != nil {
		return err
	}

	if len(jobs) == 0 {
		return
	}

	err = nil
	for _, job := range jobs {
		if err = hub.PushWithoutPersist(job); err != nil {
			log.Printf("通道已满: %v", err)
		}
	}
	return err
}

// Listen 监听任务队列, 随时将任务从二级缓冲通道移入一级缓冲通道(任务重排); 也负责任务持久化
func (hub *JobHub) Listen() {
	for {
		select {
		case job, ok := <-hub.secBuffer:
			if !ok {
				// 说明通道已经关闭
				return
			}
			if job != nil { // job不为空才压入一级缓冲
				hub.PriBuffer <- job
			}
		case <-hub.ctxListener.Done():
			return
		}
	}
}
func (hub *JobHub) StartAll() {
	go hub.StartPool()
	go hub.Listen()
}

func (hub *JobHub) SaveJobs() {
	var jobs []*Job
	for job := range hub.PriBuffer {
		jobs = append(jobs, job)
	}
	for job := range hub.secBuffer {
		jobs = append(jobs, job)
	}

	if len(jobs) > 0 {
		if err := hub.Persistor.BatchJobSave(jobs); err != nil {
			log.Printf("离线前尝试存储任务, 但是失败: %v", err)
		}
	}
}

func (hub *JobHub) Shutdown() {
	if hub == nil {
		log.Printf("任务队列管理器未初始化")
		return
	}

	hub.cancelListener() // 停止监听协程动态

	hub.waitAllWorkers.Wait()
	hub.poolCancel() // 停止任务协程池

	close(hub.PriBuffer) // 注意: 向已经关闭的通道写入数据会发生Panic
	close(hub.secBuffer)

	hub.SaveJobs() // 离线前尝试存储任务
}
