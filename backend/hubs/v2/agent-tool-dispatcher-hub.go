package v2

import (
	monitorV2 "backend/entity/monitor/v2"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"runtime/debug"
	"sync"
	"time"

	"github.com/tmc/langchaingo/llms"
)

/*
给LLM Agent单独设计的降采样精度的SNMP采集函数
做着做着发现好像也没啥必要降低采集精度, 毕竟是瞬时指标, 量不大
*/

// FixedAction4LLM 预制SNMP请求动作(适配Agent而设计)
//
// values是用于SET动作的新值
type FixedAction4LLM func(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error)

// ExpandedAction4LLM 扩展SNMP请求动作(适配Agent而设计)
type ExpandedAction4LLM func(ctx context.Context, m monitorV2.MonitorV2, values []any,
	action string, oids []string) (result any, err error)

// 返回值键名 (以K大写字母开头)
var (
	KSysName4LLM     = "系统名称"
	KSysDescr4LLM    = "系统描述"
	KSysLocation4LLM = "设备所在地"
	KSysContact4LLM  = "系统联系人信息"

	KOSType4LLM = "系统类型"
	KTarget4LLM = "远程主机地址"

	KCPUStat4LLM   = "CPU瞬时统计信息"
	KMemStat4LLM   = "内存瞬时统计信息"
	KSysUptime4LLM = "系统已运行时间"

	KDiskStats4LLM  = "磁盘统计信息"
	KNetIfStats4LLM = "网络接口统计信息"
	KSysMetric4LLM  = "系统指标"
)

// simpleInventoryDetect4LLM 执行基础资产发现，获取设备系统名称、描述、位置和联系人信息
func simpleInventoryDetect4LLM(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	name, _ := m.GetSysName()
	descr, _ := m.GetSysDescr()
	location, _ := m.GetSysLocation()
	contact, _ := m.GetSysContact()

	return map[string]any{
		KSysName4LLM:     name,
		KSysDescr4LLM:    descr,
		KSysLocation4LLM: location,
		KSysContact4LLM:  contact,
		KOSType4LLM:      m.GetOSType(),
	}, nil
}

func sysUpTimeFormat(uptime uint32) string {
	realSeconds := uptime / 100

	days := realSeconds / 86400
	hours := (realSeconds % 86400) / 3600
	minutes := (realSeconds % 3600) / 60
	seconds := realSeconds % 60
	return fmt.Sprintf("%v天%v小时%v分%v秒", days, hours, minutes, seconds)
}

// coreHealthCheck4LLM 执行核心健康检查，获取CPU、内存和系统已运行时间
func coreHealthCheck4LLM(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	cpu, err := m.GetCPUStat()
	if err != nil {
		return nil, err
	}
	mem, err := m.GetMemoryStat()
	if err != nil {
		return nil, err
	}
	uptime, err := m.GetSysUpTime()

	var uptimeTuned any
	if err == nil {
		uptimeTuned = sysUpTimeFormat(uptime)
	} else {
		uptimeTuned = "无法获取系统已运行时间, 可能原因是网络波动"
	}

	return map[string]any{
		KCPUStat4LLM:   cpu,
		KMemStat4LLM:   mem,
		KSysUptime4LLM: uptimeTuned,
	}, nil
}

// fullSystemSnapshot4LLM 执行系统完整快照，获取系统指标和已运行时间
func fullSystemSnapshot4LLM(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	metrics, err := m.GetSystemMetrics()
	if err != nil {
		return nil, err
	}
	uptime, err := m.GetSysUpTime()

	var uptimeTuned any
	if err == nil {
		uptimeTuned = sysUpTimeFormat(uptime)
	} else {
		uptimeTuned = "无法获取系统已运行时间, 可能原因是网络波动"
	}

	return map[string]any{
		KSysMetric4LLM: metrics,
		KSysUptime4LLM: uptimeTuned,
		KTarget4LLM:    m.GetTarget(), // 添加目标设备信息
	}, nil
}

// storageAndNetworkOverview4LLM 执行存储和网络概览，获取磁盘统计信息和网络接口统计信息
func storageAndNetworkOverview4LLM(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	disks, err := m.GetDiskStats()
	if err != nil {
		return nil, err
	}
	nets, err := m.NetIfStats()
	if err != nil {
		return nil, err
	}

	return map[string]any{
		KDiskStats4LLM:  disks,
		KNetIfStats4LLM: nets,
	}, nil
}

// heartbeat4LLM 执行心跳检测，获取目标设备的名称
func heartbeat4LLM(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	if err := m.Connect(); err != nil {
		return "连接已断开", err
	}
	name, err := m.GetSysName()
	if err != nil {
		return "目标不可达", err
	}
	return "远程主机仍存活: " + name, nil
}

// remoteReboot4LLM 执行远程重启，返回错误
func remoteReboot4LLM(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	return "暂不支持SNMP SET动作", ErrInterfDependencyLack
}

// SyncDispatcher4LLM 专为LLM设计的同步动作分发管理器
type SyncDispatcher4LLM struct {
	mu sync.RWMutex

	FixedActions    map[string]FixedAction
	ExpandedActions map[string]ExpandedAction
}

func DefaultSyncDispatcher4LLM() *SyncDispatcher4LLM {
	return &SyncDispatcher4LLM{
		FixedActions:    make(map[string]FixedAction),
		ExpandedActions: make(map[string]ExpandedAction),
	}
}

func (dispatcher *SyncDispatcher4LLM) Init() {
	dispatcher.FixedActions[KSimpleInventoryDetect] = simpleInventoryDetect4LLM
	dispatcher.FixedActions[KCoreHealthCheck] = coreHealthCheck4LLM
	dispatcher.FixedActions[KFullSystemSnapshot] = fullSystemSnapshot4LLM
	dispatcher.FixedActions[KStorageAndNetworkOverview] = storageAndNetworkOverview4LLM
	dispatcher.FixedActions[KHeartbeat] = heartbeat4LLM
	dispatcher.FixedActions[KRemoteReboot] = remoteReboot4LLM
}
func (dispatcher *SyncDispatcher4LLM) GetFixedAction(actionCode string) (FixedAction, error) {
	dispatcher.mu.RLock()
	defer dispatcher.mu.RUnlock()

	fn, exists := dispatcher.FixedActions[actionCode]
	if exists {
		return fn, nil
	} else {
		return nil, ErrActionCodeNotMatch
	}
}
func (dispatcher *SyncDispatcher4LLM) GetExpandedAction(actionCode string) (ExpandedAction, error) {
	dispatcher.mu.RLock()
	defer dispatcher.mu.RUnlock()

	fn, exists := dispatcher.ExpandedActions[actionCode]
	if exists {
		return fn, nil
	} else {
		return nil, ErrActionCodeNotMatch
	}
}
func (dispatcher *SyncDispatcher4LLM) GetAction(actionCode string) (fixed FixedAction, expanded ExpandedAction, err error) {
	dispatcher.mu.RLock()
	defer dispatcher.mu.RUnlock()

	fixed, exists := dispatcher.FixedActions[actionCode]
	if exists {
		return fixed, nil, nil
	} else {
		expanded, exists := dispatcher.ExpandedActions[actionCode]
		if exists {
			return nil, expanded, nil
		} else {
			return nil, nil, ErrActionCodeNotMatch
		}
	}
}
func (dispatcher *SyncDispatcher4LLM) GetActions(actionCodes []string) (fixed map[string]FixedAction, expanded map[string]ExpandedAction, errs map[string]error) {
	fixed = make(map[string]FixedAction)
	expanded = make(map[string]ExpandedAction)
	errs = make(map[string]error)

	for _, code := range actionCodes {
		fixedAction, expandedAction, err := dispatcher.GetAction(code)

		fixed[code] = fixedAction
		expanded[code] = expandedAction
		errs[code] = err
	}
	return fixed, expanded, errs
}

// FixedActionReq 用于AI调用固定动作函数时的字节JSON反序列化
type FixedActionReq struct {
	AgentId     uint     `json:"agent_id" binding:"required"`
	ActionCodes []string `json:"action_codes" binding:"omitempty"`
}

type ExpandedActionReq struct {
	FixedActionReq
}

type AgentExecutor struct {
	// monitorCache 监视器缓存实例
	monitorCache *MonitorManager

	// 动作分发器
	dispatcher *SyncDispatcher4LLM

	// 可用动作码
	AvailFixedCodes map[string]string
}

func NewAgentExecutor(
	monitorCache *MonitorManager,
) *AgentExecutor {
	exec := &AgentExecutor{
		monitorCache:    monitorCache,
		dispatcher:      DefaultSyncDispatcher4LLM(),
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
func (exec *AgentExecutor) recovery() bool {
	if err := recover(); err != nil {
		log.Printf("AgentExecutor 发生异常: %v", err)
		log.Printf("堆栈报告: %v", string(debug.Stack()))

		return false
	}
	return true
}

func (exec *AgentExecutor) batchExecute(ctx context.Context, m monitorV2.MonitorV2, actionCodes []string) (req *ActionResult) {
	result := NewActionResult()

	// 预分配键名
	for _, actionCode := range actionCodes {
		// 预分配键名
		result.Result[actionCode] = nil
		result.Errors[actionCode] = ""
	}

	wg := sync.WaitGroup{}
	var errs error
	// 启动协程执行任务
	fixedFunc, _, _ := exec.dispatcher.GetActions(actionCodes)
	for k, action := range fixedFunc {
		if action == nil {
			continue
		}

		wg.Add(1)
		go func() {
			defer wg.Done()
			result.Result[k], errs = action(ctx, m, []any{})
			if errs != nil {
				result.Errors[k] = errs.Error()
			}
		}()
	}

	wg.Wait()

	return result
}

func (exec *AgentExecutor) Execute(req *ExpandedActionReq) (result string) {
	log.Printf("LLM请求内容: %#v", req)
	/*
		defer func() {
				if !exec.recovery() {
					result = "Agent Tool执行失败"
				}
			}()
	*/

	if exec.monitorCache == nil {
		log.Printf("未初始化监视器缓存管理器")
		return ErrNilMonitorCache.Error()
	}

	m, err := exec.monitorCache.GetOrInitById(req.AgentId)
	if err != nil {
		log.Printf("无法获取有效的SNMP Client实例")
		return ErrNilClient.Error()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	res := exec.batchExecute(ctx, m, req.ActionCodes)
	log.Printf("原始动作执行结果: %#v", res)

	resBytes, err := json.Marshal(res)
	if err != nil {
		log.Printf("无法将动作执行结果序列化为JSON")
		return err.Error()
	}

	return string(resBytes)
}

// AtomicToolExecute 调用Execute方法, 但是一步到位处理Agent Tool
//
// 工具执行结果和Error都集成在一个返回值中, 一步到位生成llms.ToolCallResponse
func (exec *AgentExecutor) AtomicToolExecute(tc llms.ToolCall) (result []llms.ContentPart) {
	var res string

	var req ExpandedActionReq
	err := json.Unmarshal([]byte(tc.FunctionCall.Arguments), &req)
	if err != nil {
		log.Printf("无法将工具参数解析为JSON")
		res = ErrBadArguments.Error()
		goto End
	}

	req.FixedActionReq.ActionCodes = []string{tc.FunctionCall.Name}
	log.Printf("正在执行工具: %s", tc.FunctionCall.Name)

	res = exec.Execute(&req)
	log.Printf("工具执行结果: %v", res)

	if res == "" {
		res = ErrToolExecutionFailed.Error()
		goto End
	}

End:
	return []llms.ContentPart{
		llms.ToolCallResponse{
			ToolCallID: tc.ID,
			Name:       tc.FunctionCall.Name,
			Content:    res,
		},
	}
}

func (exec *AgentExecutor) ExportStaticTools() []llms.Tool {
	res := make([]llms.Tool, len(exec.AvailFixedCodes))
	idx := 0
	for code, descr := range exec.AvailFixedCodes {
		res[idx] = llms.Tool{
			Type: "function",
			Function: &llms.FunctionDefinition{
				Name:        code,
				Description: descr,
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"agent_id": map[string]any{
							"type": "integer",
						},
					},
				},
			},
		}
		idx++
	}
	return res
}
