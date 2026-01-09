package models

import (
	monitorV2 "backend/entity/monitor/v2"
	"database/sql/driver"
	"time"

	"github.com/goccy/go-json"
)

type CPUStat struct {
	Idle int `json:"idle"`
	Used int `json:"used"`
	// UsagePercent 使用率
	UsagePercent float64 `json:"usage_percent"`
}
type MemoryStat struct {
	Used  int `json:"used"`
	Total int `json:"total"`
	// UsagePercent 占用率
	UsagePercent float64 `json:"usage_percent"`
}

/*
NetIfStats 用于API和SSE响应的网络接口数据结构体
*/
type NetIfStats struct {
	IfName       string  `json:"if_name"`
	InFlowBytes  float64 `json:"in_flow_bytes"`
	OutFlowBytes float64 `json:"out_flow_bytes"`

	// Status bool   `json:"status"`
	// Note   string `json:"note"`
}

// DiskStats 用于API和SSE响应的磁盘数据结构体
type DiskStats struct {
	// DiskName 磁盘名称(磁盘路径)
	DiskName string `json:"disk_name"`
	// Used 磁盘已使用字节数
	Used int `json:"used"`
	// Total 磁盘总字节数
	Total int `json:"total"`
	// UsagePercent 磁盘使用率
	UsagePercent float64 `json:"usage_percent"`
}

/*
SystemMetrics 用于响应的统一系统信息数据结构体
*/
type SystemMetrics struct {
	SysAlias   string                `json:"sys_alias"`
	CPUStat    *CPUStat              `json:"cpu_stat"`
	MemoryStat *MemoryStat           `json:"memory_stat"`
	IfStats    map[string]NetIfStats `json:"if_stats"`
	DiskStats  map[string]DiskStats  `json:"disk_stats"`
	/*
		Timestamp 采集时间戳

		只用于单次采集时的调试用途；如果是从数据库中取出的记录，那么以数据库中的CreatedAt字段为准
	*/
	Timestamp time.Time `json:"timestamp"`
}

type MetricLog struct {
	Id uint `gorm:"primaryKey;autoincrement"`
	// Target SNMP客户端IP地址, 为空字符串则表示采集的是多机平均统计信息
	Target string `gorm:"comment:SNMP客户端IP地址, 为空字符串则表示采集的是多机平均统计信息;type:varchar(255)"`
	// Port SNMP目标Agent的端口号, 为零则表示采集的是多机平均统计信息
	Port uint16 `gorm:"default=161"`
	// OSType SNMP目标Agent的操作系统类型, 默认为linux(全部小写)
	OSType    string    `gorm:"default=linux;type:varchar(255);"`
	CreatedAt time.Time `gorm:"comment:采集/记录创建时间"`

	Metadata SystemMetrics `gorm:"comment:指标元数据, JSON格式;type:TEXT"`
}

func (MetricLog) TableName() string {
	return "metric_log"
}
func (sm *SystemMetrics) Scan(value any) error {
	return json.Unmarshal(value.([]byte), sm)
}
func (sm SystemMetrics) Value() (driver.Value, error) {
	return json.Marshal(sm)
}

type MetricsV2 monitorV2.CalcedSystemMetrics

type MetricLogV2 struct {
	Id uint `gorm:"primaryKey;autoincrement"`
	// AgentId 客户端在模型表中的ID
	AgentId uint
	/*
		// Target SNMP客户端IP地址, 为空字符串则表示采集的是多机平均统计信息
			Target string `gorm:"comment:SNMP客户端IP地址, 为空字符串则表示采集的是多机平均统计信息;type:varchar(255)"`
			// Port SNMP目标Agent的端口号, 为零则表示采集的是多机平均统计信息
			Port uint16 `gorm:"default=161"`
			// OSType SNMP目标Agent的操作系统类型, 默认为linux(全部小写)
			OSType    string    `gorm:"default=linux;type:varchar(255);"`
	*/
	CreatedAt time.Time `gorm:"comment:采集/记录创建时间"`

	Metadata monitorV2.CalcedSystemMetrics `gorm:"comment:指标元数据, JSON格式;type:TEXT"`
}

func (MetricLogV2) TableName() string {
	return "metric_log_v2"
}
func (sm *MetricsV2) Scan(value any) error {
	return json.Unmarshal(value.([]byte), sm)
}
func (sm MetricsV2) Value() (driver.Value, error) {
	return json.Marshal(sm)
}
