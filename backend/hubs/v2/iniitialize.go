package v2

type HubContext struct {
	MonitorManager *MonitorManager

	Collector *SNMPCollectorHub
	Persistor *SNMPPersistor

	Pusher *MetricPusherHub

	TaskHub    *JobHub
	TaskPusher *TaskResultPusherHub

	ChatPersistor        *LLMChatPersistor
	SyncActionDispatcher *SyncDispatcher4LLM

	AgentExecutor *AgentExecutor

	// 异步告警分析器
	Analyser *AnalyserHub
	// 告警推送器
	AlarmPusher *AlarmPusherHub
}
