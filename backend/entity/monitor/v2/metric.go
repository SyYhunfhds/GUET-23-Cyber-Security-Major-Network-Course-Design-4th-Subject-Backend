package v2

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"github.com/gosnmp/gosnmp"
)

// TODO: 完善统计信息结构体

// RawCPUStat 原始CPU统计信息
type RawCPUStat struct {
	User   int `json:"user"`
	System int `json:"system"`
	Idle   int `json:"idle"`

	RawUser      uint `json:"raw_user"`
	RawSystem    uint `json:"raw_system"`
	RawIdle      uint `json:"raw_idle"`
	RawWait      uint `json:"raw_wait"`
	RawKernel    uint `json:"raw_kernel"`
	RawInterrupt uint `json:"raw_interrupt"`

	LaLoadFloat []float64 `json:"la_load_float"`
}

// CalcedCPUStat 计算后的CPU统计信息
type CalcedCPUStat struct {
	// Idle 空闲CPU百分比
	Idle float64 `json:"idle"`
	// User 用户态CPU百分比
	User float64 `json:"user"`
	// System 系统态CPU百分比
	System float64 `json:"system"`
	// Used 已使用CPU百分比
	Used float64 `json:"used"`

	// LoadAverage 系统负载
	// LoadAverage []float64 `json:"load_average"`
}

type RawMemoryStat struct {
	Index        int    `json:"index"`
	ErrorName    []byte `json:"error_name"`
	TotalSwap    int    `json:"total_swap"`
	AvailSwap    int    `json:"avail_swap"`
	TotalReal    int    `json:"total_real"`
	AvailReal    int    `json:"avail_real"`
	TotalFree    int    `json:"total_free"`
	MinimumSwap  int    `json:"minimum_swap"`
	Shared       int    `json:"shared"`
	Buffer       int    `json:"buffer"`
	SwapError    int    `json:"swap_error"`
	SwapErrorMsg []byte `json:"swap_error_msg"`
}

// CalcedMemoryStat 计算后的内存统计信息
type CalcedMemoryStat struct {
	// Total 总内存大小（字节）
	Total int `json:"total"`
	// Used 已使用内存（字节）
	Used int `json:"used"`
	// Available 可用内存（字节）
	Available int `json:"available"`
	// UsagePercent 内存使用百分比
	UsagePercent float64 `json:"usage_percent"`

	// SwapTotal swap总大小（字节）
	SwapTotal int `json:"swap_total"`
	// SwapUsed swap已使用大小（字节）
	SwapUsed int `json:"swap_used"`
	// SwapAvailable swap可用大小（字节）
	SwapAvailable int `json:"swap_available"`
	// SwapUsagePercent swap使用百分比
	SwapUsagePercent float64 `json:"swap_usage_percent"`
}

type DiskStat struct {
	// DiskName 磁盘名称(磁盘路径)
	DiskName string `json:"disk_name"`
	// Used 磁盘已使用字节数
	Used int `json:"used"`
	// Total 磁盘总字节数
	Total int `json:"total"`
	// UsagePercent 磁盘使用率
	UsagePercent float64 `json:"usage_percent"`
}
type CalcedDiskStats = map[string]DiskStat

type RawDiskStats any

type flowResultWithOid struct {
	In  map[string]gosnmp.SnmpPDU
	Out map[string]gosnmp.SnmpPDU
}

type RawNetIfStat struct {
	IfName       string `json:"if_name"`
	InFlowBytes  uint64 `json:"in_flow_bytes"`
	OutFlowBytes uint64 `json:"out_flow_bytes"`

	// Status bool   `json:"status"`
	// Note   string `json:"note"`
}

// CalcedNetIfStat 计算后的网络接口统计信息
type CalcedNetIfStat struct {
	IfName string `json:"if_name"`

	// InBps 入站流量（bps）
	InBps float64 `json:"in_bps"`
	// OutBps 出站流量（bps）
	OutBps float64 `json:"out_bps"`
}

type RawNetIfStats = map[string]RawNetIfStat
type CalcedNetIfStats = map[string]CalcedNetIfStat

// type RawNetIfStats any

type RawSystemMetrics struct {
	// SysDescr   string          `json:"sys_descr"`
	// SysAlias   string          `json:"sys_alias"`
	SysUpTime  uint32          `json:"sys_uptime"`
	CPUStat    *RawCPUStat     `json:"raw_cpu_stat"`
	MemoryStat *RawMemoryStat  `json:"raw_memory_stat"`
	DiskStats  CalcedDiskStats `json:"calced_disk_stats"`
	NetIfStats RawNetIfStats   `json:"raw_netif_stats"`
	Timestamp  time.Time       `json:"timestamp"`
}

type CalcedSystemMetrics struct {
	// 标记用的
	AgentId uint `json:"agent_id"`

	// 自带的不用算
	SysUptime uint32 `json:"sys_uptime"`

	// 要算的 // 使用gorm的-标记告诉数据库不要尝试解析子结构体
	CPUStat    *CalcedCPUStat    `json:"cpu_stat" gorm:"-"`
	MemoryStat *CalcedMemoryStat `json:"memory_stat" gorm:"-"`
	NetIfStats CalcedNetIfStats  `json:"netif_stats" gorm:"-"`

	// 下面是已经算好的
	DiskStats CalcedDiskStats `json:"disk_stats" gorm:"-"`

	// 计算时的时间戳, 以两次采集数据的时间戳平均值为准
	Timestamp time.Time `json:"timestamp"`
}

func (sm *CalcedSystemMetrics) Scan(value any) error {
	return json.Unmarshal(value.([]byte), sm)
}
func (sm CalcedSystemMetrics) Value() (driver.Value, error) {
	return json.Marshal(sm)
}

type Metrics4Charts struct {
	SysUpTime []uint32  `json:"sys_uptime"`
	CPUUsage  []float64 `json:"cpu_usage"` // CPU各项指标百分比
	// MemStats  []int     `json:"mem_stats"`  // 存储内存统计信息(给不了百分比)
	MemUsage []float64 `json:"mem_usage"` // 内存利用率
	// SwapStats []int     `json:"swap_stats"` // 存储swap统计信息(给不了百分比)
	SwapUsage []float64 `json:"swap_usage"` // swap利用率

	// DiskStats 磁盘统计信息
	DiskStats map[string][]int `json:"disk_stats"`
	// DiskUsage 磁盘利用率
	DiskUsage map[string][]float64 `json:"disk_usage"`
	// 网络接口入站流量（bps）
	NetIfInStats map[string][]float64 `json:"net_if_in_stats"`
	// 网络接口出站流量（bps）
	NetIfOutStats map[string][]float64 `json:"net_if_out_stats"`

	// 毫秒时间戳
	Timestamp []int64 `json:"timestamp"`
}

func ToChartMetrics(metrics []*CalcedSystemMetrics) *Metrics4Charts {
	var res = Metrics4Charts{}
	if len(metrics) == 0 {
		return &res
	}

	size := len(metrics)
	res.SysUpTime = make([]uint32, size)
	res.CPUUsage = make([]float64, size)
	// res.MemStats = make([]int, size)
	res.MemUsage = make([]float64, size)
	// res.SwapStats = make([]int, size)
	res.SwapUsage = make([]float64, size)
	res.DiskStats = make(map[string][]int)
	res.DiskUsage = make(map[string][]float64)
	res.NetIfInStats = make(map[string][]float64)
	res.NetIfOutStats = make(map[string][]float64)
	res.Timestamp = make([]int64, size)

	for i, metric := range metrics {
		res.Timestamp[i] = metric.Timestamp.UnixMilli()

		res.SysUpTime[i] = metric.SysUptime

		res.CPUUsage[i] = metric.CPUStat.Used
		res.MemUsage[i] = metric.MemoryStat.UsagePercent
		res.SwapUsage[i] = metric.MemoryStat.SwapUsagePercent

		for diskName, diskStat := range metric.DiskStats {

			res.DiskStats[diskName] = append(res.DiskStats[diskName], diskStat.Used)
			res.DiskUsage[diskName] = append(res.DiskUsage[diskName], diskStat.UsagePercent)
		}

		for ifName, ifStat := range metric.NetIfStats {

			res.NetIfInStats[ifName] = append(res.NetIfInStats[ifName], ifStat.InBps)
			res.NetIfOutStats[ifName] = append(res.NetIfOutStats[ifName], ifStat.OutBps)
		}
	}

	return &res
}
