package v1

import (
	"backend/common"
	"backend/entity/models"
	ucdmib "backend/mibs/linux/ucd-snmp-mib"
	stdmib "backend/mibs/standard-mib"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/gosnmp/gosnmp"
)

func sysDescr2sysAlias(sysDescr string) (sysAlias string) {
	switch {
	case strings.Contains(sysDescr, "Linux"):
		return "linux"
	case strings.Contains(sysDescr, "Windows"):
		return "windows"
	case strings.Contains(sysDescr, "Cisco"):
		return "cisco"
	default:
		return ""
	}
}

// notVirIf 判断是否为非虚拟网络接口
func notVirIf(ifName string) bool {
	notLoopBack := strings.HasPrefix(ifName, "lo")
	notDockerIf := strings.HasPrefix(ifName, "docker")
	notVirtual := !strings.HasPrefix(ifName, "veth")

	return !notLoopBack && !notDockerIf && notVirtual
}

type LinuxMonitor struct {
	Target      string
	Port        uint16
	RWCommunity string
	ROCommunity string
	Version     uint
	client      *gosnmp.GoSNMP
}

func (l *LinuxMonitor) GetOSType() string {
	return Linux
}

func (l *LinuxMonitor) GetSysUpTime() (uint32, error) {
	oids := []string{
		stdmib.SysUpTime,
	}
	result, err := l.client.Get(oids)
	if err != nil {
		return 0, err
	}
	return result.Variables[0].Value.(uint32), nil
}

func (l *LinuxMonitor) GetDiskStats() (map[string]models.DiskStats, error) {
	diskNames := make(map[string]string)

	// 拿到根目录对应的OID尾部
	oid := stdmib.OidStorageDescr
	diskName := ""
	err := l.client.Walk(oid, func(dataUnit gosnmp.SnmpPDU) error {
		diskName = string(dataUnit.Value.([]byte))
		if diskName == "/" {
			diskNames[getOidIndex(dataUnit.Name)] = diskName
		}
		// diskNames[getOidIndex(dataUnit.Name)] = diskName

		return nil
	})
	if err != nil {
		return nil, err
	}
	log.Printf("获得根目录磁盘名称信息: %#v", diskNames)

	// 获取根目录的磁盘块总数目
	disksTotalBlocks := make(map[string]int)
	oid = stdmib.OidStorageTotalUnits
	err = l.client.Walk(oid, func(dataUnit gosnmp.SnmpPDU) error {
		if _, exists := diskNames[getOidIndex(dataUnit.Name)]; exists {
			disksTotalBlocks[getOidIndex(dataUnit.Name)] = dataUnit.Value.(int)
		}
		return nil
	})

	// 获取磁盘块大小
	oid = stdmib.OidStorageAllocationUnits
	disksAllocationUnits := make(map[string]int)
	err = l.client.Walk(oid, func(dataUnit gosnmp.SnmpPDU) error {
		if _, exists := diskNames[getOidIndex(dataUnit.Name)]; exists {
			disksAllocationUnits[getOidIndex(dataUnit.Name)] = dataUnit.Value.(int)
		}
		return nil
	})

	// 获取已使用的块数
	oid = stdmib.OidStorageUsed
	disksUsed := make(map[string]int)
	err = l.client.Walk(oid, func(dataUnit gosnmp.SnmpPDU) error {
		if _, exists := diskNames[getOidIndex(dataUnit.Name)]; exists {
			disksUsed[getOidIndex(dataUnit.Name)] = dataUnit.Value.(int)
		}
		return nil
	})

	result := map[string]models.DiskStats{}
	for oid, diskName := range diskNames {
		result[diskName] = models.DiskStats{
			DiskName:     diskName,
			Used:         disksUsed[oid] * disksAllocationUnits[oid],
			Total:        disksTotalBlocks[oid] * disksAllocationUnits[oid],
			UsagePercent: float64(disksUsed[oid]) / float64(disksTotalBlocks[oid]),
		}
	}

	return result, nil
}

func (l *LinuxMonitor) GetVersion() uint {
	return l.Version
}

func (l *LinuxMonitor) GetPort() uint16 {
	return l.Port
}

func (l *LinuxMonitor) GetTarget() string {
	return l.Target
}

func (l *LinuxMonitor) getByOIDs(oids []string) ([]gosnmp.SnmpPDU, error) {
	result, err := l.client.Get(oids)
	if err != nil {
		return nil, err
	}
	return result.Variables, nil
}

func getOidIndex(oid string) string {
	idx := strings.LastIndex(oid, ".")
	return oid[idx:]
}

/*
GetIfStats 获取网络接口统计信息
*/
func (l *LinuxMonitor) GetIfStats() (map[string]models.NetIfStats, error) {
	dur := time.Second * 1

	oid := stdmib.OidIfOperStatus
	// ifOnline := make([]int, 0)
	onlineWithOid := map[string]int{}
	onlineCount := 0
	err := l.client.Walk(oid, func(dataUnit gosnmp.SnmpPDU) error {
		online := dataUnit.Value.(int)
		// ifOnline = append(ifOnline, online)

		onlineWithOid[getOidIndex(dataUnit.Name)] = online

		if online == 1 {
			onlineCount++
		}
		return nil
	})

	oid = stdmib.OidIfName
	// var ifNames = make([]string, len(ifOnline))
	var ifNamesWithOid = make(map[string]string, len(onlineWithOid))
	err = l.client.Walk(oid, func(dataUnit gosnmp.SnmpPDU) error {
		// ifNames[idx] = string(dataUnit.Value.([]byte))
		ifNamesWithOid[getOidIndex(dataUnit.Name)] = string(dataUnit.Value.([]byte))
		return nil
	})
	if err != nil {
		return nil, err
	}

	idx := 0
	// 获取流量节点
	inFlowBaseOid := stdmib.OidIfHCInOctets
	inFlowOids := make([]string, len(ifNamesWithOid))
	err = l.client.Walk(inFlowBaseOid, func(dataUnit gosnmp.SnmpPDU) error {
		inFlowOids[idx] = dataUnit.Name
		idx++
		return nil
	})
	if err != nil {
		return nil, err
	}
	idx = 0
	outFlowBaseOid := stdmib.OidIfHCOutOctets
	outFlowOids := make([]string, len(ifNamesWithOid))
	err = l.client.Walk(outFlowBaseOid, func(dataUnit gosnmp.SnmpPDU) error {
		outFlowOids[idx] = dataUnit.Name
		idx++
		return nil
	})
	if err != nil {
		return nil, err
	}
	idx = 0

	// log.Printf("初始化SNMP轮询协程辅助参数……")

	/*
		type FlowResult struct {
				In  []gosnmp.SnmpPDU
				Out []gosnmp.SnmpPDU
			}
			resultChan := make(chan FlowResult, 2)
	*/
	type FlowResultWithOid struct {
		In  map[string]gosnmp.SnmpPDU
		Out map[string]gosnmp.SnmpPDU
	}
	resultWithOidChan := make(chan FlowResultWithOid, 2)

	collectFlow := func() {
		wg := sync.WaitGroup{}
		wg.Add(2)
		// var inVars, outVars []gosnmp.SnmpPDU
		var inVarsWithOid, outVarsWithOid = make(map[string]gosnmp.SnmpPDU, len(ifNamesWithOid)), make(map[string]gosnmp.SnmpPDU, len(ifNamesWithOid))

		go func() {
			defer wg.Done()
			result, err := l.getByOIDs(inFlowOids)
			if err == nil {
				// inVars = result

				for _, v := range result {
					inVarsWithOid[getOidIndex(v.Name)] = v
				}
			}
		}()
		go func() {
			defer wg.Done()
			result, err := l.getByOIDs(outFlowOids)
			if err == nil {
				// outVars = result

				for _, v := range result {
					outVarsWithOid[getOidIndex(v.Name)] = v
				}
			}
		}()

		wg.Wait()
		resultWithOidChan <- FlowResultWithOid{
			In:  inVarsWithOid,
			Out: outVarsWithOid,
		}

	}
	// log.Printf("第一次采样……")
	collectFlow()

	// log.Printf("等待一秒……")
	time.Sleep(dur)

	// log.Printf("第二次采样……")
	collectFlow()

	sample1stWithOid := <-resultWithOidChan
	sample2ndWithOid := <-resultWithOidChan

	resultWithOid := make(map[string]models.NetIfStats, len(ifNamesWithOid))

	for lastOid, ifName := range ifNamesWithOid {
		if onlineWithOid[lastOid] == 1 && notVirIf(ifName) {
			resultWithOid[lastOid] = models.NetIfStats{
				IfName:       ifName,
				InFlowBytes:  (float64(sample2ndWithOid.In[lastOid].Value.(uint64)) - float64(sample1stWithOid.In[lastOid].Value.(uint64))) / dur.Seconds(),
				OutFlowBytes: (float64(sample2ndWithOid.Out[lastOid].Value.(uint64)) - float64(sample1stWithOid.Out[lastOid].Value.(uint64))) / dur.Seconds(),
			}
		}
	}

	return resultWithOid, nil
}

/*
GetCPUStats 获取CPU使用率

返回值:
- []float64: CPU统计状态数组, 第一个数为空闲, 第二个数为使用率
- error: 错误信息, 若操作成功则为null
*/
func (l *LinuxMonitor) GetCPUStats() (*models.CPUStat, error) {
	oids := []string{
		ucdmib.SSCpuIdle,
	}

	result, err := l.client.Get(oids)
	if err != nil {
		return nil, err
	}

	idle := result.Variables[0].Value.(int)
	usage := 100 - idle

	return &models.CPUStat{
		Used:         usage,
		Idle:         idle,
		UsagePercent: float64(usage) / 100,
	}, nil
}

func (l *LinuxMonitor) GetMemoryStats() (*models.MemoryStat, error) {
	oids := []string{
		ucdmib.MemTotalReal,
		ucdmib.MemAvailReal,
	}
	result, err := l.client.Get(oids)
	if err != nil {
		return nil, err
	}
	total := result.Variables[0].Value.(int)
	avail := result.Variables[1].Value.(int)

	return &models.MemoryStat{
		Total:        total,
		Used:         total - avail,
		UsagePercent: float64(total-avail) / float64(total),
	}, nil
}

func (l *LinuxMonitor) GetSysDescr() (*string, error) {
	if l.client == nil {
		return nil, common.ErrAgentNotConnect
	}

	oids := []string{
		stdmib.SysDescr,
	}
	result, err := l.client.Get(oids)
	if err != nil {
		return nil, err
	}

	msg := string(result.Variables[0].Value.([]byte))
	return &msg, nil
}

// upgrade 切换团体至可读可写团体
func (l *LinuxMonitor) upgrade() {
	l.client.Community = l.RWCommunity
}

// downgrade 降级团体至只读团体
func (l *LinuxMonitor) downgrade() {
	l.client.Community = l.ROCommunity
}

func (l *LinuxMonitor) Connect() error {
	if l.Version > 2 {
		panic("尚不支持SnmpV3连接")
	}
	// 默认使用只读团体名称创建连接
	l.client = &gosnmp.GoSNMP{
		Target:    l.Target,
		Port:      l.Port,
		Community: l.RWCommunity,
		Version:   gosnmp.Version2c,
		Timeout:   1 * time.Second,
		Retries:   0,
	}
	return l.client.Connect()
}

func (l *LinuxMonitor) GetMetrics() (*models.SystemMetrics, error) {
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
		res, err := l.GetCPUStats()
		if err == nil {
			cpuStats = res
		}
	}()

	go func() {
		defer wg.Done()
		res, err := l.GetMemoryStats()
		if err == nil {
			memoryUsage = res
		}
	}()

	go func() {
		defer wg.Done()
		// TODO Linux GetIfStats疑似失效
		res, err := l.GetIfStats()
		if err == nil {
			ifStats = res
		} else {
			log.Printf("Linux 网络统计接口异常: %v", err)
		}
	}()

	go func() {
		defer wg.Done()
		res, err := l.GetSysDescr()
		if err == nil {
			sysAlias = sysDescr2sysAlias(*res)
		}
	}()

	go func() {
		defer wg.Done()
		// TODO Linux GetDiskStats疑似失效
		res, err := l.GetDiskStats()
		if err == nil {
			diskStats = res
		} else {
			log.Printf("Linux 磁盘统计接口异常: %v", err)
		}
	}()
	wg.Wait()

	return &models.SystemMetrics{
		CPUStat:    cpuStats,
		MemoryStat: memoryUsage,
		IfStats:    ifStats,
		SysAlias:   sysAlias,
		DiskStats:  diskStats,

		Timestamp: time.Now(),
	}, nil
}

func (l *LinuxMonitor) GetIfStatsV2(duration time.Duration) (map[string]models.NetIfStats, error) {
	oid := stdmib.OidIfOperStatus
	// ifOnline := make([]int, 0)
	onlineWithOid := map[string]int{}
	onlineCount := 0
	err := l.client.Walk(oid, func(dataUnit gosnmp.SnmpPDU) error {
		online := dataUnit.Value.(int)
		// ifOnline = append(ifOnline, online)

		onlineWithOid[getOidIndex(dataUnit.Name)] = online

		if online == 1 {
			onlineCount++
		}
		return nil
	})

	oid = stdmib.OidIfName
	// var ifNames = make([]string, len(ifOnline))
	var ifNamesWithOid = make(map[string]string, len(onlineWithOid))
	err = l.client.Walk(oid, func(dataUnit gosnmp.SnmpPDU) error {
		// ifNames[idx] = string(dataUnit.Value.([]byte))
		ifNamesWithOid[getOidIndex(dataUnit.Name)] = string(dataUnit.Value.([]byte))
		return nil
	})
	if err != nil {
		return nil, err
	}

	idx := 0
	// 获取流量节点
	inFlowBaseOid := stdmib.OidIfHCInOctets
	inFlowOids := make([]string, len(ifNamesWithOid))
	err = l.client.Walk(inFlowBaseOid, func(dataUnit gosnmp.SnmpPDU) error {
		inFlowOids[idx] = dataUnit.Name
		idx++
		return nil
	})
	if err != nil {
		return nil, err
	}
	idx = 0
	outFlowBaseOid := stdmib.OidIfHCOutOctets
	outFlowOids := make([]string, len(ifNamesWithOid))
	err = l.client.Walk(outFlowBaseOid, func(dataUnit gosnmp.SnmpPDU) error {
		outFlowOids[idx] = dataUnit.Name
		idx++
		return nil
	})
	if err != nil {
		return nil, err
	}
	idx = 0

	type FlowResultWithOid struct {
		In  map[string]gosnmp.SnmpPDU
		Out map[string]gosnmp.SnmpPDU
	}
	resultWithOidChan := make(chan FlowResultWithOid, 2)

	collectFlow := func() {
		wg := sync.WaitGroup{}
		wg.Add(2)
		// var inVars, outVars []gosnmp.SnmpPDU
		var inVarsWithOid, outVarsWithOid = make(map[string]gosnmp.SnmpPDU, len(ifNamesWithOid)), make(map[string]gosnmp.SnmpPDU, len(ifNamesWithOid))

		go func() {
			defer wg.Done()
			result, err := l.getByOIDs(inFlowOids)
			if err == nil {
				// inVars = result

				for _, v := range result {
					inVarsWithOid[getOidIndex(v.Name)] = v
				}
			}
		}()
		go func() {
			defer wg.Done()
			result, err := l.getByOIDs(outFlowOids)
			if err == nil {
				// outVars = result

				for _, v := range result {
					outVarsWithOid[getOidIndex(v.Name)] = v
				}
			}
		}()

		wg.Wait()
		resultWithOidChan <- FlowResultWithOid{
			In:  inVarsWithOid,
			Out: outVarsWithOid,
		}

	}
	// log.Printf("第一次采样……")
	collectFlow()

	// log.Printf("等待一秒……")
	time.Sleep(duration)

	// log.Printf("第二次采样……")
	collectFlow()

	sample1stWithOid := <-resultWithOidChan
	sample2ndWithOid := <-resultWithOidChan

	resultWithOid := make(map[string]models.NetIfStats, len(ifNamesWithOid))

	for lastOid, ifName := range ifNamesWithOid {
		if onlineWithOid[lastOid] == 1 && notVirIf(ifName) {

			/*
				排查发现这里偶尔会出现空类型断言错误……
			*/
			rawInflowbytes := sample2ndWithOid.In[lastOid].Value
			if rawInflowbytes == nil {
				continue
			}
			outflowbytes := sample2ndWithOid.Out[lastOid].Value
			if outflowbytes == nil {
				continue
			}

			resultWithOid[lastOid] = models.NetIfStats{
				IfName:       ifName,
				InFlowBytes:  (float64(sample2ndWithOid.In[lastOid].Value.(uint64)) - float64(sample1stWithOid.In[lastOid].Value.(uint64))) / duration.Seconds(),
				OutFlowBytes: (float64(sample2ndWithOid.Out[lastOid].Value.(uint64)) - float64(sample1stWithOid.Out[lastOid].Value.(uint64))) / duration.Seconds(),
			}
		}
	}

	return resultWithOid, nil
}
func (l *LinuxMonitor) GetMetricsV2(duration time.Duration) (result *models.SystemMetrics, err error) {
	if duration.Seconds() <= 0 {
		duration = time.Second * 1 // 默认采集间隔为1秒
	}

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
		res, err := l.GetCPUStats()
		if err == nil {
			cpuStats = res
		}
	}()

	go func() {
		defer wg.Done()
		res, err := l.GetMemoryStats()
		if err == nil {
			memoryUsage = res
		}
	}()

	go func() {
		defer wg.Done()
		defer func() {
			if r := recover(); r != nil {
				log.Printf("Linux 获取接口数据异常: %v", r)
			}
			result = &models.SystemMetrics{
				Timestamp:  time.Now(),
				CPUStat:    cpuStats,
				MemoryStat: memoryUsage,
				IfStats:    ifStats,
				SysAlias:   sysAlias,
				DiskStats:  diskStats,
			}
			err = ErrSNMPValueAssert
		}()
		res, err := l.GetIfStatsV2(duration)
		if err == nil {
			ifStats = res
		}
	}()

	go func() {
		defer wg.Done()
		res, err := l.GetSysDescr()
		if err == nil {
			sysAlias = sysDescr2sysAlias(*res)
		}
	}()

	go func() {
		defer wg.Done()
		res, err := l.GetDiskStats()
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

		Timestamp: time.Now(),
	}, nil
}

func (l *LinuxMonitor) Close() error {
	if l.client != nil {
		return l.client.Conn.Close()
	}
	return nil
}
