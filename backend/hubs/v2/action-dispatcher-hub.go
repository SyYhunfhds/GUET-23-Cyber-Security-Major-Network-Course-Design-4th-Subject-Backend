package v2

import (
	monitorV2 "backend/entity/monitor/v2"
	"context"
	"sync"
)

/*
AtomicDispatcher 原子性动作分发器
*/

// 动作键名 (以K大写字母开头)

var (
	KSimpleInventoryDetect     = "基础资产发现"
	KCoreHealthCheck           = "核心健康自检"
	KFullSystemSnapshot        = "全量系统快照"
	KStorageAndNetworkOverview = "存储与网络概览"
	KHeartbeat                 = "心跳/连接活性检测"
	KRemoteReboot              = "远程重启"
)

// 返回值键名 (以K大写字母开头)
var (
	KSysName     = "sys_name"
	KSysDescr    = "sys_descr"
	KSysLocation = "sys_location"
	KSysContact  = "sys_contact"

	KOSType = "os_type"
	KTarget = "target"

	KCPUStat   = "cpu_stat"
	KMemStat   = "mem_stat"
	KSysUptime = "sys_uptime"

	KDiskStats  = "disk_stats"
	KNetIfStats = "net_if_stats"
	KSysMetric  = "sys_metric"
)

// FixedAction 预制SNMP请求动作
//
// values是用于SET动作的新值
type FixedAction func(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error)

// ExpandedAction 扩展SNMP请求动作
type ExpandedAction func(ctx context.Context, m monitorV2.MonitorV2, values []any,
	action string, oids []string) (result any, err error)

func defaultFixedAction(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	return "别看了, 没东西的", ErrInterfDependencyLack
}
func defaultExpandedAction(ctx context.Context, m monitorV2.MonitorV2, values []any,
	action string, oids []string) (result any, err error) {
	return "别看了, 没东西的", ErrInterfDependencyLack
}

// 定义固定函数
func simpleInventoryDetect(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	name, _ := m.GetSysName()
	descr, _ := m.GetSysDescr()
	location, _ := m.GetSysLocation()
	contact, _ := m.GetSysContact()

	return map[string]any{
		KSysName:     name,
		KSysDescr:    descr,
		KSysLocation: location,
		KSysContact:  contact,
		KOSType:      m.GetOSType(),
	}, nil
}
func coreHealthCheck(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	cpu, err := m.GetCPUStat()
	if err != nil {
		return nil, err
	}
	mem, err := m.GetMemoryStat()
	if err != nil {
		return nil, err
	}
	uptime, _ := m.GetSysUpTime()

	return map[string]any{
		KCPUStat:   cpu,
		KMemStat:   mem,
		KSysUptime: uptime,
	}, nil
}
func fullSystemSnapshot(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	metrics, err := m.GetSystemMetrics()
	if err != nil {
		return nil, err
	}
	uptime, _ := m.GetSysUpTime()

	return map[string]any{
		KSysMetric: metrics,
		KSysUptime: uptime,
		KTarget:    m.GetTarget(), // 添加目标设备信息
	}, nil
}
func storageAndNetworkOverview(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	disks, err := m.GetDiskStats()
	if err != nil {
		return nil, err
	}
	nets, err := m.NetIfStats()
	if err != nil {
		return nil, err
	}

	return map[string]any{
		KDiskStats:  disks,
		KNetIfStats: nets,
	}, nil
}
func heartbeat(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	if err := m.Connect(); err != nil {
		return "连接已断开", err
	}
	name, err := m.GetSysName()
	if err != nil {
		return "目标不可达", err
	}
	return "远程主机仍存活: " + name, nil
}
func remoteReboot(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	return "", ErrInterfDependencyLack
}

// AsyncDispatcher 异步动作分发管理器
type AsyncDispatcher struct {
	mu sync.RWMutex

	FixedActions    map[string]FixedAction
	ExpandedActions map[string]ExpandedAction
}

func DefaultAsyncDispatcher() *AsyncDispatcher {
	return &AsyncDispatcher{
		FixedActions:    make(map[string]FixedAction),
		ExpandedActions: make(map[string]ExpandedAction),
	}
}
func (dispatcher *AsyncDispatcher) Init() {
	dispatcher.FixedActions[KSimpleInventoryDetect] = simpleInventoryDetect
	dispatcher.FixedActions[KCoreHealthCheck] = coreHealthCheck
	dispatcher.FixedActions[KFullSystemSnapshot] = fullSystemSnapshot
	dispatcher.FixedActions[KStorageAndNetworkOverview] = storageAndNetworkOverview
	dispatcher.FixedActions[KHeartbeat] = heartbeat
	dispatcher.FixedActions[KRemoteReboot] = remoteReboot
}
func (dispatcher *AsyncDispatcher) GetFixedAction(actionCode string) FixedAction {
	dispatcher.mu.RLock()
	defer dispatcher.mu.RUnlock()

	fn, exists := dispatcher.FixedActions[actionCode]
	if exists {
		return fn
	} else {
		return func(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
			return "别看了，没东西的", ErrActionCodeNotMatch
		}
	}
}
func (dispatcher *AsyncDispatcher) GetExpandedAction(actionCode string) ExpandedAction {
	dispatcher.mu.RLock()
	defer dispatcher.mu.RUnlock()

	fn, exists := dispatcher.ExpandedActions[actionCode]
	if exists {
		return fn
	} else {
		return func(ctx context.Context, m monitorV2.MonitorV2, values []any,
			action string, oids []string) (result any, err error) {
			return "别看了，没东西的", ErrActionCodeNotMatch
		}
	}
}
func (dispatcher *AsyncDispatcher) GetAction(actionCode string) (fixed FixedAction, expanded ExpandedAction) {
	dispatcher.mu.RLock()
	defer dispatcher.mu.RUnlock()

	fixed, exists := dispatcher.FixedActions[actionCode]
	if exists {
		return fixed, nil
	} else {
		expanded, exists := dispatcher.ExpandedActions[actionCode]
		if exists {
			return nil, expanded
		} else {
			return func(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
					return "别看了，没东西的", ErrActionCodeNotMatch
				}, func(ctx context.Context, m monitorV2.MonitorV2, values []any,
					action string, oids []string) (result any, err error) {
					return "别看了，没东西的", ErrActionCodeNotMatch
				}
		}
	}
}
func (dispatcher *AsyncDispatcher) GetActions(actionCodes []string) (fixed map[string]FixedAction, expanded map[string]ExpandedAction) {
	fixed = make(map[string]FixedAction)
	expanded = make(map[string]ExpandedAction)

	for _, code := range actionCodes {
		fixedAction, expandedAction := dispatcher.GetAction(code)
		if fixedAction != nil {
			fixed[code] = fixedAction
		}
		if expandedAction != nil {
			expanded[code] = expandedAction
		}
	}
	return fixed, expanded
}
