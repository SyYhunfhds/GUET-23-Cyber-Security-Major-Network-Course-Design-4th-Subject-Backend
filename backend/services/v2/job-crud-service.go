package v2

import (
	"backend/entity/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StrArray []string
type ActionResult struct {
	Result map[string]any `json:"result,omitempty"` // 兼容多个动作的返回值

	Errors map[string]string `json:"errors,omitempty"` // 如果原子任务出现异常, 可以放在这里; ActionCode作为键名
}
type SimpleJob struct {
	// AgentId SNMP客户端ID, 必填, 并且不能为0或负数
	AgentId uint `json:"agent_id" bind:"required"`
	// UUID 任务标识, 以便前端精准更新任务状态; 不用填, 填了也给你覆盖
	UUID string `json:"uuid" bind:"omitempty"`
	// ActionCode 任务动作码; 可以不填, 但不填后端就不知道要干什么
	ActionCode []string `json:"action_code" bind:"omitempty"`
	// Intent 动作意图, 后端会存储动作意图到数据库中，留作备份和安全审计; 可以不填
	Intent string `json:"intent" binding:"omitempty"`

	// SpecializedAction 精准动作, 如GET、SET、Walk等, 如果选择这个接口那么一次只能执行一个动作; 可选
	SpecializedAction string `json:"specialized_action" bind:"omitempty"`
	// OIDs OID列表(都只能给一个动作用); 可选, 和SpecializedAction配合使用
	OIDs []string `json:"oids" bind:"omitempty"`
	// State 0: 等待, 1: 运行中, 2: 运行完成, 3: 运行失败, 4: 运行取消, 5: 运行异常退出; 可选, 填了也会被后端覆盖
	State int `json:"state" bind:"omitempty"`
}

func (sj *SimpleJob) PostInit() {
	sj.UUID = uuid.New().String()
}

type DetailedJob struct {
	Id uint `json:"id"`

	AgentId    uint     `json:"agent_id"`
	UUID       string   `gorm:"column:uuid;unique" json:"uuid"`                        // 任务标识, 以便前端精准更新任务状态
	ActionCode StrArray `gorm:"column:action_code;serializer:json" json:"action_code"` // 任务动作码, 是一系列snake_case单词组, 异步动作分发器据此执行不同操作

	Intent            string   `json:"intent"`
	SpecializedAction string   `gorm:"specialized_action" json:"specialized_action"` // 精准动作, 如GET、SET、Walk等, 如果选择这个接口那么一次只能执行一个动作
	OIDs              StrArray `gorm:"column:oids;serializer:json" json:"oids"`      // OID列表(都只能给一个动作用)

	// State 任务状态, 0: 等待, 1: 运行中, 2: 运行完成, 3: 运行失败, 4: 运行取消, 5: 异常退出
	State     int          `json:"state"` // 任务状态
	Result    ActionResult `gorm:"serializer:json;comment:任务结果" json:"result,omitempty"`
	CreatedAt time.Time    `gorm:"comment:任务创建时间" json:"created_at"` // 任务创建时间
	UpdatedAt time.Time    `gorm:"comment:任务更新时间" json:"updated_at"`
}

type JobAccurateQuery struct {
	UUID string `form:"uuid" json:"uuid" binding:"required"`
}
type JobListQuery struct {
	// PageNum 页码; 可选, 后端会初始化为1 (索引从1开始)
	PageNum int `form:"page_num" json:"page_num" binding:"omitempty"`
	// PageSize 每页数量; 可选, 后端会初始化为20
	PageSize int `form:"page_size" json:"page_size" binding:"omitempty"`
}

func (jq *JobListQuery) PostInit() {
	if jq.PageNum <= 0 {
		jq.PageNum = 1
	}
	if jq.PageSize <= 0 {
		jq.PageSize = 20
	}
}

type JobService struct {
	DB *gorm.DB
}

func NewJobService(db *gorm.DB) *JobService {
	return &JobService{
		DB: db,
	}
}
func (js *JobService) CreateJob(job *SimpleJob) (res *models.Job, err error) {
	completeJob := &models.Job{
		UUID:              job.UUID,
		AgentId:           job.AgentId,
		ActionCode:        job.ActionCode,
		Intent:            job.Intent,
		OIDs:              job.OIDs,
		SpecializedAction: job.SpecializedAction,
		State:             &job.State,
	}

	if err := js.DB.Model(&models.Job{}).
		Create(&completeJob).Error; err != nil {
		return nil, err
	}

	return completeJob, nil
}
func (js *JobService) GetJobByUUID(jobUUID string) (job *DetailedJob, err error) {
	if err := js.DB.Model(&models.Job{}).
		Where("uuid = ?", jobUUID).
		First(&job).Error; err != nil {
		return &DetailedJob{}, err
	}

	return &DetailedJob{}, nil
}

// GetUndoneAndDoneJobs 获取所有未完成和已完成的任务
func (js *JobService) GetUndoneAndDoneJobs(size int) (jobs []DetailedJob, err error) {
	jobs = []DetailedJob{}

	if err := js.DB.Model(&models.Job{}).
		Order("updated_at desc").
		Where("state <= ?", 2).
		Limit(size).
		Find(&jobs).Error; err != nil {
		return []DetailedJob{}, err
	}

	return jobs, nil
}

// GetCancelledJobs 获取所有已取消和异常退出的的任务
func (js *JobService) GetCancelledJobs(size int) (jobs []DetailedJob, err error) {
	jobs = []DetailedJob{}

	if err := js.DB.Model(&models.Job{}).
		Order("updated_at desc").
		Where("state > ?", 2).
		Limit(size).
		Find(&jobs).Error; err != nil {
		return []DetailedJob{}, err
	}

	return jobs, nil
}

func (js *JobService) GetJobsByPage(req *JobListQuery) (jobs []DetailedJob, err error) {
	jobs = []DetailedJob{}

	if err := js.DB.Model(&models.Job{}).
		Order("updated_at desc, state asc").
		Limit(req.PageSize).
		Offset((req.PageNum - 1) * req.PageSize).
		Find(&jobs).Error; err != nil {
		return []DetailedJob{}, err
	}

	return jobs, nil
}
