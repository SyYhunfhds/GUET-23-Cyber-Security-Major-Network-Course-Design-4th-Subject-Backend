package v2

import "errors"

// 其他异常

var (
	ErrBadArguments = errors.New("参数错误, 无法进行JSON反序列化")
)

// 动作分发器初始化阶段异常

var (
	ErrNilClient                = errors.New("无效的SNMP客户端实例, 无法用于数据采集")
	ErrNeedActionCode           = errors.New("缺少动作码")
	ErrSpecializedActionNotImpl = errors.New("SNMP原生动作未实现")
)

// 异步动作分发器 异常

var (
	ErrNilMonitorCache = errors.New("SNMP Monitor 缓存实例未初始化, 无法获取SNMP client实例")

	ErrJobIsNil = errors.New("任务为空")

	ErrJobBufferBacklog = errors.New("任务队列长度突破阈值, 请注意请求频次")
	ErrJobBufferFull    = errors.New("任务队列已满, 已丢弃该任务")

	ErrActionCodeNotMatch = errors.New("找不到指定名称的SNMP Action")

	ErrInterfDependencyLack = errors.New("接口依赖存在欠缺")
)

// 同步动作分发器异常

var (
	ErrToolExecutionFailed = errors.New("agent Tool 执行失败")
)

// 消息持久化管理器异常

var (
	ErrNilMessage             = errors.New("消息为空")
	ErrMsgPersistorBufferFull = errors.New("消息缓冲队列已满")
)
