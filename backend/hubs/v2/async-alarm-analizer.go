package v2

import (
	"backend/core"
	monitorV2 "backend/entity/monitor/v2"
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AlertType = string

// AlertTypeHealthy 目标设备无忧
const AlertTypeHealthy AlertType = "healthy"

// AlertTypeWarning 警报, 需要用户注意
const AlertTypeWarning AlertType = "warning"

// AlertTypeCritical 紧急, 需要立即处理
const AlertTypeCritical AlertType = "critical"

// AlertTypeLostConnect 设备丢失连接
const AlertTypeLostConnect AlertType = "lost_connect"

func newAlarmMessage(subject string, action string, alarmType AlertType) string {
	return fmt.Sprintf("%v%v%v阈值", subject, action, alarmType)
	// 比如 CPU利用率 突破 了 警报阈值
}
func newHealthyAlarmMessage(subject string) string {
	return newAlarmMessage(subject, "位于", AlertTypeHealthy)
}
func newWarningAlarmMessage(subject string) string {
	return newAlarmMessage(subject, "突破", AlertTypeWarning)
}
func newCriticalAlarmMessage(subject string) string {
	return newAlarmMessage(subject, "突破", AlertTypeCritical)
}
func newLostConnectAlarmMessage(subject string) string {
	return newAlarmMessage(subject, "丢失连接", AlertTypeLostConnect)
}

// 返回值键名(用于告警消息)

var (
	KAlertDevice = "device"
	KAlertCPU    = "cpu_stat"
	KAlertMem    = "memory_stat"
	KAlertDisk   = "disk_stat"
	KAlertNetIf  = "netif_stats"
)

type AlarmMessage struct {
	// AgentId SNMP客户端数据库中的ID
	AgentId uint `json:"agent_id"`
	// Timestamp 分析数据时的时间(时间戳)
	Timestamp int64 `json:"timestamp"`

	// Type 告警类型(为healthy、warning、critical、lost_connect)
	Type map[string]AlertType `json:"type"`
	// Digest 告警摘要
	Digest string `json:"-"`
	// Payload 消息载荷(存储触发告警的内容)
	Payload map[string]any `json:"-"`
}

// 做这些的时候已经是项目大后期了, 真没什么点子了
func analyseCPUThreshold(
	metric *monitorV2.CalcedSystemMetrics, config core.CPUAlarm, payload map[string]any,
) (alert AlertType) {
	alert = AlertTypeHealthy

	cpuStatics := metric.CPUStat
	if cpuStatics == nil {
		return AlertTypeLostConnect
	}

	switch {
	case cpuStatics.Idle == 0: // 空闲率不可能为0, 如果为0, 说明采集超时了
		payload[KAlertCPU] = cpuStatics
		alert = AlertTypeLostConnect
	case cpuStatics.Used >= config.CPUUsage.Warning:
		payload[KAlertCPU] = cpuStatics
		alert = AlertTypeWarning
	case cpuStatics.Used >= config.CPUUsage.Critical:
		payload[KAlertCPU] = cpuStatics
		alert = AlertTypeCritical
	default:
		// 匹配不到就没事
	}

	return alert
}
func analyseMemThreshold(
	metric *monitorV2.CalcedSystemMetrics, config core.MemoryAlarm, payload map[string]any,
) (alert AlertType) {
	alert = AlertTypeHealthy

	memStatics := metric.MemoryStat
	if memStatics == nil {
		return AlertTypeLostConnect
	}

	switch {
	case memStatics.Total == 0 || memStatics.UsagePercent == 0: // 总内存为0, 说明采集超时了
		payload[KAlertMem] = memStatics
		alert = AlertTypeLostConnect
	case memStatics.UsagePercent >= config.MemoryUsage.Warning:
		payload[KAlertMem] = memStatics
		alert = AlertTypeWarning
	case memStatics.UsagePercent >= config.MemoryUsage.Critical:
		payload[KAlertMem] = memStatics
		alert = AlertTypeCritical
	}

	return alert
}

// analyseNetworkThreshold 网络流量阈值分析, 无法实现, 因为无法判断底层网卡究竟带宽多高
func analyseNetworkThreshold(
	metric *monitorV2.CalcedSystemMetrics, config core.NetworkAlarm, payload map[string]any,
) (alert AlertType) {
	alert = AlertTypeHealthy

	return alert
}

// 异步告警分析器, 依赖配置文件所定义的报警规则
// 从SNMP Collector获取计算数据进行解析, 通过Fan-Out扇出架构向前端路由推送报警消息
//
/*
由AnalyzerHub从SNMPCollector接一条通道出来, 获取计算好的平均数据
判断数据是否达到阈值——如果达到阈值, 则发送报警消息

由AlarmFanoutHub从AlarmPusherHub接收报警消息
推送给各个AlarmClient端

控制器每次接收到一个请求就创建一个新的AlarmClient, 接收推送消息
*/

// AnalyserHub 异步告警分析器
type AnalyserHub struct {
	log *zap.SugaredLogger // 日志记录器

	// alarmConfig 告警设置
	alarmConfig core.AlarmConfig

	// Buffer 从处理好的数据里取出数据进行阈值判断
	bufferSize int
	Buffer     chan *monitorV2.CalcedSystemMetrics

	alarmMsgChanSize int
	alarmMsgChan     chan *AlarmMessage

	// 分析协程
	workerSize   int
	workerWG     sync.WaitGroup
	workerCtx    context.Context
	workerCancel context.CancelFunc
}

func NewAnalyserHub(
	log *zap.SugaredLogger,
	alarmConfig core.AlarmConfig,
	bufferSize int,
	alarmMsgChan chan *AlarmMessage,
	workerSize int,
) *AnalyserHub {
	hub := &AnalyserHub{
		log:          log,
		alarmConfig:  alarmConfig,
		bufferSize:   bufferSize,
		alarmMsgChan: alarmMsgChan,
		workerSize:   workerSize,
	}
	return hub
}

func (hub *AnalyserHub) open() {
	if hub.alarmMsgChanSize <= 0 {
		hub.alarmMsgChanSize = 128
	}

	if hub.bufferSize <= 0 {
		hub.bufferSize = 128
	}
	hub.Buffer = make(chan *monitorV2.CalcedSystemMetrics, hub.bufferSize)
}

func (hub *AnalyserHub) analyse(data *monitorV2.CalcedSystemMetrics) *AlarmMessage {
	msg := &AlarmMessage{}
	msg.AgentId = data.AgentId

	msg.Type = map[string]AlertType{}
	msg.Payload = map[string]any{}

	msg.Type[KAlertCPU] = analyseCPUThreshold(data, hub.alarmConfig.CPU, msg.Payload)
	msg.Type[KAlertMem] = analyseMemThreshold(data, hub.alarmConfig.Memory, msg.Payload)
	msg.Type[KAlertNetIf] = analyseNetworkThreshold(data, hub.alarmConfig.Network, msg.Payload)

	return msg
}

// 分析worker
func (hub *AnalyserHub) worker() {
	defer func() {
		hub.workerWG.Done()
	}()

	for {
		select {
		case data := <-hub.Buffer:
			var msg *AlarmMessage
			if data != nil {
				msg = hub.analyse(data)
			} else {
				digest := newLostConnectAlarmMessage(fmt.Sprintf("SNMP Agent [%v]号", data.AgentId))
				msg = &AlarmMessage{
					AgentId: data.AgentId,
					Digest:  digest,
					Type: map[string]AlertType{
						KAlertDevice: AlertTypeLostConnect,
					},
				}
			}
			msg.Timestamp = time.Now().Unix()

			select {
			case hub.alarmMsgChan <- msg:
			default:
				// hub.log.Warnf("告警消息通道已满, 将丢弃最早的消息")
				<-hub.alarmMsgChan
				hub.alarmMsgChan <- msg
			}
			// hub.log.Infof("已生成并透传告警消息: %v", msg)
			// hub.log.Infof("[%v]消息通道长度为: %v", hub.alarmMsgChan, len(hub.alarmMsgChan))

		case <-hub.workerCtx.Done():
			return
		}
	}
}

func (hub *AnalyserHub) startWorkers() {
	if hub.workerSize <= 0 {
		hub.workerSize = 1 // 一个就够了
	}

	for i := 0; i < hub.workerSize; i++ {
		hub.workerWG.Add(1)
		go hub.worker()
	}
	hub.log.Infof("已启动%v个分析协程", hub.workerSize)
}

func (hub *AnalyserHub) Start() {
	hub.log.Infof("异步分析服务正在初始化")

	hub.workerCtx, hub.workerCancel = context.WithCancel(context.Background())
	hub.workerWG = sync.WaitGroup{}

	hub.open()
	hub.startWorkers()
	hub.log.Infof("异步分析服务初始化完成")
}
func (hub *AnalyserHub) Stop() {
	hub.log.Infof("异步分析服务正在关闭")
	hub.workerCancel() // 关闭worker协程
	hub.workerWG.Wait()

	close(hub.alarmMsgChan) // 由调用方关闭通道
	hub.log.Infof("异步分析服务已关闭")
}

// AlarmClient 告警客户端
type AlarmClient struct {
	Identifier string // UUID做标识符

	LatestMsg chan *AlarmMessage // 用来缓冲消息
	Chan      chan *AlarmMessage
}

func NewAlarmClient(chanSize int) *AlarmClient {
	if chanSize <= 0 {
		chanSize = 16
	}

	return &AlarmClient{
		Identifier: uuid.New().String(),
		LatestMsg:  make(chan *AlarmMessage, 1),
		Chan:       make(chan *AlarmMessage, chanSize),
	}
}

// AlarmPusherHub 告警推送服务
type AlarmPusherHub struct {
	log *zap.SugaredLogger

	msgPusherChanSize int
	MsgPusherChan     chan *AlarmMessage // 和分析器共用一个

	mu      sync.RWMutex
	clients map[string]*AlarmClient

	registerChanSize   int
	Register           chan *AlarmClient
	unregisterChanSize int
	Unregister         chan *AlarmClient

	hubCtx    context.Context
	hubCancel context.CancelFunc

	workerSize int
	workerWG   sync.WaitGroup
}

func NewAlarmPusherHub(workerSize int, msgChanSize int,
	log *zap.SugaredLogger,
	registerChanSize int,
	unregisterChanSize int,
) *AlarmPusherHub {
	return &AlarmPusherHub{
		log: log,

		msgPusherChanSize: msgChanSize,

		registerChanSize:   registerChanSize,
		unregisterChanSize: unregisterChanSize,
		workerSize:         workerSize,
		workerWG:           sync.WaitGroup{}, // 初始化WaitGroup

		MsgPusherChan: make(chan *AlarmMessage),
	}
}

func (hub *AlarmPusherHub) open() {
	hub.hubCtx, hub.hubCancel = context.WithCancel(context.Background())

	hub.clients = make(map[string]*AlarmClient)

	hub.MsgPusherChan = make(chan *AlarmMessage, hub.msgPusherChanSize)

	hub.Register = make(chan *AlarmClient, hub.registerChanSize)
	hub.Unregister = make(chan *AlarmClient, hub.unregisterChanSize)
}

// Client 注册管理协程
func (hub *AlarmPusherHub) worker() {
	// ticker := time.NewTicker(time.Second)

	defer func() {
		hub.workerWG.Done()
		// ticker.Stop()
	}()

	for {
		select {
		case client := <-hub.Register:
			hub.mu.Lock()
			hub.clients[client.Identifier] = client
			hub.mu.Unlock()
		case client := <-hub.Unregister:
			hub.mu.Lock()
			if _, exists := hub.clients[client.Identifier]; exists {
				delete(hub.clients, client.Identifier)
			}
			hub.mu.Unlock()
			if client.Chan != nil {
				close(client.Chan)
			}
		case msg := <-hub.MsgPusherChan:
			// hub.log.Infof("推送器已收到告警日志: %#v", msg)
			// hub.log.Infof("当前共有%v个客户端", len(hub.clients))
			hub.mu.RLock()

			for client := range hub.clients {
				select {
				case hub.clients[client].Chan <- msg:
					// hub.log.Infof("已推送告警消息给客户端: %s, 缓冲区长度为%v", client, len(hub.clients[client].Chan))
				default:
					hub.log.Warnf("client %s channel is full, drop message", client)
				}
			}
			hub.mu.RUnlock()
		case <-hub.hubCtx.Done():
			return
		}
	}
}

func (hub *AlarmPusherHub) startPool() {
	if hub.workerSize <= 0 {
		hub.workerSize = 1 // 一个就够了
	}

	for i := 0; i < hub.workerSize; i++ {
		hub.workerWG.Add(1)
		go hub.worker()
	}
	hub.log.Infof("已启动%v个告警消息推送协程", hub.workerSize)
}

func (hub *AlarmPusherHub) Start() {
	hub.log.Infof("告警推送服务正在初始化")
	hub.open()
	hub.startPool()

	hub.log.Infof("告警推送服务初始化完成")
}
func (hub *AlarmPusherHub) Stop() {
	hub.log.Infof("告警推送服务正在关闭")
	hub.hubCancel()
	hub.workerWG.Wait() // 等待协程退出
	hub.log.Infof("告警推送服务已关闭")
}
