package v1

type HubDispatcher struct {
	MetricHub       *MetricStateHub
	MetricClientHub *MetricStateClientHub
}

// Hubs 所有异步实例的管理器
var Hubs = &HubDispatcher{
	MetricHub: MetricStateHubInst,
}
