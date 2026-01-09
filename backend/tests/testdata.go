package tests

import (
	"backend/DTO"
	monitor_v2 "backend/entity/monitor/v2"
)

var kaliAgentCfg = &DTO.AgentConfigDTO{
	Target:      "192.168.100.133",
	Port:        161,
	RWCommunity: "SyYhunfhds",
	ROCommunity: "bQgAaIbBdCcY",
	Version:     2,
}
var KaliAgent, _ = monitor_v2.NewLinuxMonitorV2(kaliAgentCfg)

// var AppCtx = tools.NewAppContext()
