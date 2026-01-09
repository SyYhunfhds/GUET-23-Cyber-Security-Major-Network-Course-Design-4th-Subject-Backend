package v1

import (
	"backend/entity/models"
	stdmib "backend/mibs/standard-mib"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/gosnmp/gosnmp"
)

type WindowsMonitor struct {
	Target      string
	Port        uint16
	RWCommunity string
	ROCommunity string
	Version     uint
	client      *gosnmp.GoSNMP
}

func (w *WindowsMonitor) GetMetricsV2(duration time.Duration) (*models.SystemMetrics, error) {
	//TODO implement me
	panic("implement me")
}

func (w *WindowsMonitor) GetSysUpTime() (uint32, error) {
	oids := []string{
		stdmib.SysUpTime,
	}
	result, err := w.client.Get(oids)
	if err != nil {
		return 0, err
	}
	return result.Variables[0].Value.(uint32), nil
}
func getDiskRootName(diskName string) string {
	if diskName == "" {
		return ""
	}

	return strings.Split(diskName, "\\")[0]
}
func (w *WindowsMonitor) GetDiskStats() (map[string]models.DiskStats, error) {
	diskNames := make(map[string]string)

	// 拿到根目录对应的OID尾部
	oid := stdmib.OidStorageDescr
	diskName := ""
	err := w.client.Walk(oid, func(dataUnit gosnmp.SnmpPDU) error {
		diskName = string(dataUnit.Value.([]byte))
		if strings.Contains(diskName, ":\\") {
			diskNames[getOidIndex(dataUnit.Name)] = diskName
		}
		// diskNames[getOidIndex(dataUnit.Name)] = diskName

		return nil
	})
	if err != nil {
		return nil, err
	}
	log.Printf("获得磁盘名称信息: %#v", diskNames)

	// 获取根目录的磁盘块总数目
	disksTotalBlocks := make(map[string]int)
	oid = stdmib.OidStorageTotalUnits
	err = w.client.Walk(oid, func(dataUnit gosnmp.SnmpPDU) error {
		if _, exists := diskNames[getOidIndex(dataUnit.Name)]; exists {
			disksTotalBlocks[getOidIndex(dataUnit.Name)] = dataUnit.Value.(int)
		}
		return nil
	})

	// 获取磁盘块大小
	oid = stdmib.OidStorageAllocationUnits
	disksAllocationUnits := make(map[string]int)
	err = w.client.Walk(oid, func(dataUnit gosnmp.SnmpPDU) error {
		if _, exists := diskNames[getOidIndex(dataUnit.Name)]; exists {
			disksAllocationUnits[getOidIndex(dataUnit.Name)] = dataUnit.Value.(int)
		}
		return nil
	})

	// 获取已使用的块数
	oid = stdmib.OidStorageUsed
	disksUsed := make(map[string]int)
	err = w.client.Walk(oid, func(dataUnit gosnmp.SnmpPDU) error {
		if _, exists := diskNames[getOidIndex(dataUnit.Name)]; exists {
			disksUsed[getOidIndex(dataUnit.Name)] = dataUnit.Value.(int)
		}
		return nil
	})

	result := map[string]models.DiskStats{}
	for oid, diskName := range diskNames {
		if disksAllocationUnits[oid] == 0 { // 过滤幽灵磁盘
			continue
		}

		used := disksUsed[oid] * disksAllocationUnits[oid]
		total := disksTotalBlocks[oid] * disksAllocationUnits[oid]
		usagePercent := float64(used) / float64(total)

		result[getDiskRootName(diskName)] = models.DiskStats{
			DiskName:     diskName,
			Used:         used,
			Total:        total,
			UsagePercent: usagePercent,
		}
	}
	// log.Printf("获得磁盘统计信息: %#v", result)

	return result, nil
}

func (w *WindowsMonitor) GetOSType() string {
	return Windows
}

func (w *WindowsMonitor) GetVersion() uint {
	return w.Version
}

func (w *WindowsMonitor) GetPort() uint16 {
	return w.Port
}

func (w *WindowsMonitor) GetTarget() string {
	return w.Target
}

func (w *WindowsMonitor) GetIfStats() (map[string]models.NetIfStats, error) {
	return map[string]models.NetIfStats{}, nil
}

func (w *WindowsMonitor) GetCPUStats() (*models.CPUStat, error) {
	return &models.CPUStat{}, nil
}

// TODO 实现Windows下内存统计接口

func (w *WindowsMonitor) GetMemoryStats() (*models.MemoryStat, error) {
	return &models.MemoryStat{}, nil
}

func (w *WindowsMonitor) GetSysDescr() (*string, error) {
	oids := []string{stdmib.SysDescr}
	result, err := w.client.Get(oids)
	if err != nil {
		return nil, err
	}
	res := string(result.Variables[0].Value.([]byte))
	return &res, nil
}

func (w *WindowsMonitor) Connect() error {
	if w.Version > 2 {
		panic("尚不支持SnmpV3连接")
	}
	// 默认使用只读团体名称创建连接
	w.client = &gosnmp.GoSNMP{
		Target:    w.Target,
		Port:      w.Port,
		Community: w.RWCommunity,
		Version:   gosnmp.Version2c,
		Timeout:   1 * time.Second,
		Retries:   0,
	}
	return w.client.Connect()
}

// TODO 实现Windows下主要指标统计接口

func (w *WindowsMonitor) GetMetrics() (*models.SystemMetrics, error) {
	wg := sync.WaitGroup{}
	wg.Add(5)
	var (
		cpuStats    *models.CPUStat
		memoryUsage *models.MemoryStat
		ifStats     map[string]models.NetIfStats
		sysAlias    string
		diskStats   map[string]models.DiskStats
	)
	ifStats = make(map[string]models.NetIfStats)

	go func() {
		defer wg.Done()
		res, err := w.GetCPUStats()
		if err == nil {
			cpuStats = res
		}
	}()

	go func() {
		defer wg.Done()
		res, err := w.GetMemoryStats()
		if err == nil {
			memoryUsage = res
		}
	}()

	go func() {
		defer wg.Done()
		res, err := w.GetIfStats()
		if err == nil {
			ifStats = res
		}
	}()

	go func() {
		defer wg.Done()
		res, err := w.GetSysDescr()
		if err == nil {
			sysAlias = sysDescr2sysAlias(*res)
		}
	}()

	go func() {
		defer wg.Done()
		res, err := w.GetDiskStats()
		if err == nil {
			diskStats = res
		}
	}()
	wg.Wait()

	return &models.SystemMetrics{
		CPUStat:    cpuStats,
		MemoryStat: memoryUsage,
		IfStats:    ifStats,
		SysAlias:   sysAlias,
		DiskStats:  diskStats,
	}, nil
}

func (w *WindowsMonitor) Close() error {
	if w.client != nil {
		return w.client.Conn.Close()
	}
	return nil
}
