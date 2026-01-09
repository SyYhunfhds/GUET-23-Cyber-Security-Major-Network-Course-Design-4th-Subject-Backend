package main

import (
	hubV2 "backend/hubs/v2"
	"time"
)

var collectorDone chan struct{} = make(chan struct{}, 1)
var pusherDone chan struct{} = make(chan struct{}, 1)
var taskPoolDone chan struct{} = make(chan struct{}, 1) // 控制启动协程池初始化
var hubsDone chan struct{} = make(chan struct{}, 1)

var MonitorManagerV2 *hubV2.MonitorManager
var MetricCollector *hubV2.SNMPCollectorHub
var MetricPersistor *hubV2.SNMPPersistor

var MetricAlertPusher *hubV2.AlarmPusherHub
var MetricAnalyzer *hubV2.AnalyserHub

var TaskPoolHub *hubV2.JobHub
var TaskResultPusher *hubV2.TaskResultPusherHub

func StartMetricCollectorV2() {
	MonitorManagerV2 = hubV2.NewMonitorManager(AppCtx.DB)
	if err := MonitorManagerV2.InitMonitor(); err != nil {
		AppCtx.SimpleLog.Errorf("初始化SNMP监视器缓存管理器V2失败: %v", err)
	}
	go MonitorManagerV2.AddMonitor()
	AppCtx.SimpleLog.Infof("SNMP监视器缓存管理器初始化完毕, 正在监听动态监视器添加通道")

	AppCtx.SimpleLog.Infof("正在初始化SNMP数据采集服务管理器V2")

	MetricPersistor = hubV2.NewSNMPPersistor(AppCtx)
	AppCtx.SimpleLog.Infof("采集数据持久化管理器初始化完毕")
	go MetricPersistor.RunPersistor()
	AppCtx.SimpleLog.Infof("采集数据持久化管理器已启动协程")

	// 分析通道缓存为128
	MetricAlertPusher = hubV2.NewAlarmPusherHub(
		1, 128,
		AppCtx.SimpleLog,
		16, 128,
	)
	MetricAlertPusher.Start()
	AppCtx.SimpleLog.Infof("异步采集数据告警推送服务已初始化完毕")
	MetricAnalyzer = hubV2.NewAnalyserHub(
		AppCtx.SimpleLog,    // 日志
		AppCtx.Config.Alarm, // 阈值配置
		0,
		MetricAlertPusher.MsgPusherChan,
		0,
	)
	MetricAnalyzer.Start()
	AppCtx.SimpleLog.Infof("异步采集数据分析服务已初始化完毕")

	// 把采集数据分析缓冲通道传给分析服务
	MetricCollector = hubV2.NewCollectorHub(MetricAnalyzer.Buffer)
	MetricCollector.Init()
	AppCtx.SimpleLog.Infof("采集服务管理器初始化完毕, 当前在线采集协程共计%v个", MetricCollector.Size())
	go ScanAvailMonitor()

	AppCtx.SimpleLog.Infof("数据持久化管道当前长度为%v", len(hubV2.ToPersistDataChan))

	collectorDone <- struct{}{}
	close(collectorDone)
}
func ScanAvailMonitor() {
	ticker := time.NewTicker(time.Second * 5)
	defer func() {
		ticker.Stop()
	}()

	for {
		select {
		case <-ticker.C:
			monitors := MonitorManagerV2.GetAllMonitors()
			// AppCtx.SimpleLog.Infof("正在扫描SNMP监视器建立监视器V2缓存, 共%v个", len(monitors))
			for id, monitor := range monitors {
				// sysDescr, _ := monitor.GetSysDescr()
				// AppCtx.SimpleLog.Infof("正在初始化SNMP监视器[%v] %v", id, sysDescr)
				if monitor.GetOSType() != "linux" {
					// AppCtx.SimpleLog.Infof("暂不支持%s系统, 敬请期待", monitor.GetOSType())
					continue
				}
				// 这里死活检测不到已开启的协程
				if MetricCollector.IsAgentRunning(id) {
					// AppCtx.SimpleLog.Infof("[%v]已存在, 跳过", sysDescr)
					continue
				} else {
					// AppCtx.SimpleLog.Infof("[%v]尚未拥有对应的采集协程", sysDescr)
				}

				if err := monitor.Connect(); err != nil {
					// AppCtx.SimpleLog.Errorf("连接SNMP监视器失败: %v", err)
					continue
				}

				// AppCtx.SimpleLog.Infof("正在为[%v]启动SNMP数据采集协程", sysDescr)
				go MetricCollector.StartAgent(id, time.Second*1, monitor)

			}
			AppCtx.SimpleLog.Infof("已启动SNMP数据采集协程, 当前在线采集协程共计%v个", MetricCollector.Size())
		}
	}
}

var MetricPusherHub *hubV2.MetricPusherHub

func StartMetricClientPusherV2() {
	defer func() {
		taskPoolDone <- struct{}{}
		close(taskPoolDone)
	}()

	for {
		select {
		case <-collectorDone:
			MetricPusherHub = hubV2.NewMetricPusherHub()
			AppCtx.SimpleLog.Infof("已初始化SNMP数据推送服务管理器")

			go MetricPusherHub.ListenLatestData() // 监听最新数据
			AppCtx.SimpleLog.Infof("正在监听最新采集数据")
			go MetricPusherHub.RunPusher()
			AppCtx.SimpleLog.Infof("已启动SNMP数据推送服务")

			return
		default:
			time.Sleep(time.Second * 5)
			AppCtx.SimpleLog.Infof("等待数据采集服务启动完毕")
		}
	}
}

func StartTaskPoolV2() {
	// TaskPoolInitLock.Unlock() // 尝试解锁, 但会阻塞, 这样就达到了目的
	// 锁的上锁和释放必须在同一协程中进行, 否则可能会遇到时序问题带来的二次锁释放Panic
	defer func() {
		pusherDone <- struct{}{} // 可以打包Hubs异步管理器了
		close(pusherDone)
	}()

	AppCtx.SimpleLog.Infof("正在初始化任务协程池和任务结果扇出管理器")
	for {
		select {
		case <-taskPoolDone:
			TaskPoolHub = hubV2.NewJobHub(
				32, 128, 16,
				AppCtx.DB, MonitorManagerV2,
			)
			TaskPoolHub.Init()
			TaskPoolHub.StartPool()
			go TaskPoolHub.Listen()
			AppCtx.SimpleLog.Infof("任务协程池初始化完毕")

			TaskResultPusher = hubV2.NewTaskResultPusherHub()
			TaskResultPusher.ListenLatestResult()
			TaskResultPusher.RunPusher()
			AppCtx.SimpleLog.Infof("任务结果扇出管理器初始化完毕")
			return
		default:
			time.Sleep(time.Second * 3)
			AppCtx.SimpleLog.Infof("等待任务协程池启动完毕")
		}
	}
}

type HubDispatcher struct {
	MonitorManager *hubV2.MonitorManager

	Collector *hubV2.SNMPCollectorHub
	Persistor *hubV2.SNMPPersistor

	Pusher *hubV2.MetricPusherHub

	TaskHub    *hubV2.JobHub
	TaskPusher *hubV2.TaskResultPusherHub
}

var Hubs *HubDispatcher
var HubContext *hubV2.HubContext

func PatchHubs() {
	defer func() {
		hubsDone <- struct{}{}
		close(hubsDone)
	}()

	for {
		select {
		case <-pusherDone:
			Hubs = &HubDispatcher{
				MonitorManager: MonitorManagerV2,
				Collector:      MetricCollector,
				Persistor:      MetricPersistor,
				Pusher:         MetricPusherHub,
				TaskPusher:     TaskResultPusher,
				TaskHub:        TaskPoolHub,
			}
			HubContext = &hubV2.HubContext{
				MonitorManager: MonitorManagerV2,
				Collector:      MetricCollector,
				Persistor:      MetricPersistor,
				Pusher:         MetricPusherHub,
				TaskPusher:     TaskResultPusher,
				TaskHub:        TaskPoolHub,

				Analyser:    MetricAnalyzer,
				AlarmPusher: MetricAlertPusher,

				// 下面是一些经测试不会阻塞初始化流程的服务
				ChatPersistor:        hubV2.NewLLMChatPersistor(AppCtx.DB),
				SyncActionDispatcher: hubV2.DefaultSyncDispatcher4LLM(),
				AgentExecutor:        hubV2.NewAgentExecutor(MonitorManagerV2),
			}

			HubContext.ChatPersistor.Start()
			AppCtx.SimpleLog.Infof("已启动LLM聊天记录持久化服务")
			HubContext.SyncActionDispatcher.Init()
			AppCtx.SimpleLog.Infof("已初始化同步操作分发器")
			AppCtx.SimpleLog.Infof("已初始化Agent Tool执行器")

			AppCtx.SimpleLog.Infof("已初始化各类异步服务实例")
			return
		default:
			time.Sleep(time.Second * 5)
			AppCtx.SimpleLog.Infof("等待数据推送服务启动完毕才可以初始化Hub集合器")
		}
	}
}
