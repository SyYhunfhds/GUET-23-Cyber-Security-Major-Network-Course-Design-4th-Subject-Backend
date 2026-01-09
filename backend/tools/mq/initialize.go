package mq

import (
	"backend/entity/monitor/v1"
)

func init() {
	AvailMonitorChan = make(chan v1.Monitor, MonitorChanCap)
}
