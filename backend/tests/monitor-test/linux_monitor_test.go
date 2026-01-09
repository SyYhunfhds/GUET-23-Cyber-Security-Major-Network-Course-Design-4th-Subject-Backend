package monitor_test

import (
	"backend/DTO"
	monitor_v2 "backend/entity/monitor/v2"
	hubV2 "backend/hubs/v2"
	"fmt"
	"log"
	"strings"
	"testing"
)

var kaliAgentCfg = &DTO.AgentConfigDTO{
	Target:      "192.168.100.133",
	Port:        161,
	RWCommunity: "SyYhunfhds",
	ROCommunity: "bQgAaIbBdCcY",
	Version:     2,
}
var kaliAgent, _ = monitor_v2.NewLinuxMonitorV2(kaliAgentCfg)

func initAllAgents() {
	_ = kaliAgent.Connect()
}

func TestIsLinuxOS(t *testing.T) {
	//t.Parallel() // 显式声明可以并行测试

	osType := kaliAgent.GetOSType()
	fmt.Printf("系统类型(静态字符串)为%v", osType)
	if osType != "linux" {
		t.Errorf("应为Linux系统")
	}
}
func TestGetSysDescr(t *testing.T) {
	//t.Parallel()

	sysDescr, err := kaliAgent.GetSysDescr()
	fmt.Printf("系统描述信息为%v", sysDescr)
	if err != nil {
		t.Errorf("获取系统描述信息失败: %v", err)
	} else if sysDescr == "" {
		t.Errorf("系统描述信息为空")
	} else if !strings.Contains(sysDescr, "Linux") {
		t.Errorf("系统描述信息%v显示当前Agent不为Linux系统", sysDescr)
	}
}

func TestGetSysLocation(t *testing.T) {
	sysLocation, err := kaliAgent.GetSysLocation()
	fmt.Printf("系统位置信息为%v", sysLocation)
	if err != nil {
		t.Errorf("获取系统位置信息失败: %v", err)
	}
}
func TestGetSysContact(t *testing.T) {
	//t.Parallel()

	sysContact, err := kaliAgent.GetSysContact()
	fmt.Printf("系统联系人信息为%v", sysContact)
	if err != nil {
		t.Errorf("获取系统联系人信息失败: %v", err)
	}
}
func TestGetSysName(t *testing.T) {
	//t.Parallel()

	sysName, err := kaliAgent.GetSysName()
	fmt.Printf("系统名称为%v", sysName)
	if err != nil {
		t.Errorf("获取系统名称失败: %v", err)
	}
}

func TestGetSysUptime(t *testing.T) {
	//t.Parallel()

	sysUpTime, err := kaliAgent.GetSysUpTime()
	fmt.Printf("系统运行时间%v秒", sysUpTime)
	if err != nil {
		t.Errorf("获取系统运行时间失败: %v", err)
	}
}
func TestGetCPUStat(t *testing.T) {
	//t.Parallel()

	cpuStat, err := kaliAgent.GetCPUStat()
	fmt.Printf("CPU使用率%v", cpuStat)
	if err != nil {
		t.Errorf("获取CPU统计信息失败: %v", err)
	}
}
func TestGetMemoryStat(t *testing.T) {
	//t.Parallel()

	memStat, err := kaliAgent.GetMemoryStat()
	fmt.Printf("内存统计信息为%v", memStat)
	if err != nil {
		t.Errorf("获取内存统计信息失败: %v", err)
	}
}
func TestGetDiskStats(t *testing.T) {
	//t.Parallel()

	diskStats, err := kaliAgent.GetDiskStats()
	fmt.Printf("磁盘统计信息为%v", diskStats)
	if err != nil {
		t.Errorf("获取磁盘统计信息失败: %v", err)
	}
}
func TestGetNetIfStats(t *testing.T) {
	//t.Parallel()

	ifStats, err := kaliAgent.NetIfStats()
	fmt.Printf("网络接口统计信息为%v", ifStats)
	if err != nil {
		t.Errorf("获取网络接口统计信息失败: %v", err)
	}
}
func TestGetSystemMetrics(t *testing.T) {
	//t.Parallel()

	sysMetrics, err := kaliAgent.GetSystemMetrics()
	fmt.Printf("聚合查询结果为\n%#v\n", sysMetrics)
	if sysMetrics == nil {
		t.Errorf("聚合查询结果为空")
		return
	} else {
		fmt.Printf("聚合查询中CPU结果为%#v\n", sysMetrics.CPUStat)
		fmt.Printf("聚合查询中内存结果为%#v\n", sysMetrics.MemoryStat)
	}
	if err != nil {
		t.Errorf("获取聚合结果失败: %v", err)
	}

	switch {
	case sysMetrics.SysUpTime == 0:
		t.Errorf("系统运行时间采集失败或系统刚刚重启")
	case sysMetrics.CPUStat == nil || sysMetrics.CPUStat == (&monitor_v2.RawCPUStat{}):
		t.Errorf("CPU统计信息采集失败")
	case sysMetrics.MemoryStat == nil || sysMetrics.MemoryStat == (&monitor_v2.RawMemoryStat{}):
		t.Errorf("内存统计信息采集失败")
	case sysMetrics.DiskStats == nil:
		t.Errorf("磁盘统计信息采集失败")
	case sysMetrics.NetIfStats == nil:
		t.Errorf("网络接口统计信息采集失败")
	}
}

func TestUniqueClient(t *testing.T) {
	pusher1 := hubV2.NewMetricPusherHub()
	pusher2 := hubV2.NewMetricPusherHub()

	client1 := pusher1.C
	client2 := pusher2.C
	log.Printf("第一个推送器的缓存地址为%v 第二个推送器的缓存地址为%v", &client1, &client2)
	if client1 != client2 {
		t.Error("两个实例的缓存实例应该相同")
	}
}
