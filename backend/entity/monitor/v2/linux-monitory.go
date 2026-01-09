package v2

import (
	"backend/DTO"
	ucd_snmp_mib "backend/mibs/linux/ucd-snmp-mib"
	stdmib "backend/mibs/standard-mib"
	"backend/utilities"
	"log"
	"sync"
	"time"

	"github.com/gosnmp/gosnmp"
)

// LinuxMonitorV2 linux监控器V2版本
type LinuxMonitorV2 struct {
	Base
}

func (l *LinuxMonitorV2) GetSysLocation() (string, error) {
	oids := []string{
		stdmib.SysLocation,
	}
	// GetByOIDs自带加锁机制
	result, err := l.GetByOIDs(oids)
	if err != nil {
		return "", err
	}
	return string(result[0].Value.([]byte)), nil
}

func (l *LinuxMonitorV2) GetSysContact() (string, error) {
	oids := []string{
		stdmib.SysContact,
	}
	// GetByOIDs自带加锁机制
	result, err := l.GetByOIDs(oids)
	if err != nil {
		return "", err
	}
	return string(result[0].Value.([]byte)), nil
}

func (l *LinuxMonitorV2) GetSysName() (string, error) {
	oids := []string{
		stdmib.SysName,
	}
	// GetByOIDs自带加锁机制
	result, err := l.GetByOIDs(oids)
	if err != nil {
		return "", err
	}
	return string(result[0].Value.([]byte)), nil
}

func (l *LinuxMonitorV2) GetOSType() string {
	return Linux
}

func (l *LinuxMonitorV2) GetSysDescr() (string, error) {
	oids := []string{
		stdmib.SysDescr,
	}
	// GetByOIDs自带加锁机制
	result, err := l.GetByOIDs(oids)
	if err != nil {
		log.Printf("使用团体名称[%v]获取[%v:%v]的系统名称时发生异常: %v", l.ROCommunity, l.Target, l.Port, err)
		return "", err
	}
	return string(result[0].Value.([]byte)), nil
}

func (l *LinuxMonitorV2) GetSysAlias() (string, error) {
	oids := []string{
		stdmib.SysDescr,
	}
	// GetByOIDs自带加锁机制
	result, err := l.GetByOIDs(oids)
	if err != nil {
		return "", err
	}
	sysDescr := result[0].Value.([]byte)
	return sysDescr2sysAlias(string(sysDescr)), nil
}

func (l *LinuxMonitorV2) GetSysUpTime() (uint32, error) {
	oids := []string{
		stdmib.SysUpTime,
	}
	result, err := l.GetByOIDs(oids)
	if err != nil {
		return 0, err
	}
	return result[0].Value.(uint32), nil
}

func (l *LinuxMonitorV2) GetCPUStat() (*RawCPUStat, error) {
	defer func() {
		if err := recover(); err != nil {
			log.Fatalf("panic: %v", err)
		}
	}()

	oids := []string{
		ucd_snmp_mib.SSCpuUser,
		ucd_snmp_mib.SSCpuSystem,
		ucd_snmp_mib.SSCpuIdle,
		ucd_snmp_mib.SSCpuRawUser,
		ucd_snmp_mib.SSCpuRawSystem,
		ucd_snmp_mib.SSCpuRawIdle,
		ucd_snmp_mib.SSCpuRawWait,
		ucd_snmp_mib.SSCpuRawKernel,
		ucd_snmp_mib.SSCpuRawInterrupt,
	}
	res, err := l.GetByOIDs(oids)
	if err != nil {
		return &RawCPUStat{}, err
	}

	result := &RawCPUStat{
		User:   res[0].Value.(int),
		System: res[1].Value.(int),
		Idle:   res[2].Value.(int),

		RawUser:      res[3].Value.(uint),
		RawSystem:    res[4].Value.(uint),
		RawIdle:      res[5].Value.(uint),
		RawWait:      res[6].Value.(uint),
		RawKernel:    res[7].Value.(uint),
		RawInterrupt: res[8].Value.(uint),
	}

	/*
		// 这是因为请求有时会超时导致空闲率变成0……
			if result.Idle == 0 {
				result.Idle = 99 // 手动修正
			}
			if result.RawIdle == 0 {
				result.RawIdle = 99 // 手动修正
			}
	*/
	return result, nil
}

func (l *LinuxMonitorV2) GetMemoryStat() (*RawMemoryStat, error) {
	defer func() {
		if err := recover(); err != nil {
			log.Printf("采集内存统计信息时报错: %v", err)
		}
	}()

	oids := []string{
		ucd_snmp_mib.MemIndex,
		ucd_snmp_mib.MemErrorName,
		ucd_snmp_mib.MemTotalSwap,
		ucd_snmp_mib.MemAvailSwap,
		ucd_snmp_mib.MemTotalReal,
		ucd_snmp_mib.MemAvailReal,
		ucd_snmp_mib.MemTotalFree,
		ucd_snmp_mib.MemMinimumSwap,
		ucd_snmp_mib.MemShared,
		ucd_snmp_mib.MemBuffer,
	}

	res, err := l.GetByOIDs(oids)
	if err != nil {
		return &RawMemoryStat{}, err
	}

	return &RawMemoryStat{
		Index:       res[0].Value.(int),
		ErrorName:   res[1].Value.([]byte),
		TotalSwap:   res[2].Value.(int),
		AvailSwap:   res[3].Value.(int),
		TotalReal:   res[4].Value.(int),
		AvailReal:   res[5].Value.(int),
		TotalFree:   res[6].Value.(int),
		MinimumSwap: res[7].Value.(int),
		Shared:      res[8].Value.(int),
	}, nil
}

func (l *LinuxMonitorV2) GetDiskStats() (CalcedDiskStats, error) {
	defer func() {
		if err := recover(); err != nil {
			log.Printf("采集磁盘统计信息时报错: %v", err)
		}
	}()

	l.mu.Lock()
	defer l.mu.Unlock() // 这里没有对Walk方法做封装, 所以必须自己加锁

	// 拿到根目录对应的OID尾部
	diskNames := make(map[string]string)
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

	result := CalcedDiskStats{}
	for oid, diskName := range diskNames {
		result[diskName] = DiskStat{
			DiskName:     diskName,
			Used:         disksUsed[oid] * disksAllocationUnits[oid],
			Total:        disksTotalBlocks[oid] * disksAllocationUnits[oid],
			UsagePercent: float64(disksUsed[oid]) / float64(disksTotalBlocks[oid]),
		}
	}

	return result, nil
}

func (l *LinuxMonitorV2) NetIfStats() (RawNetIfStats, error) {
	defer func() {
		if err := recover(); err != nil {
			log.Printf("采集网卡统计信息时报错: %v", err)
		}
	}()

	l.mu.Lock()
	// defer l.mu.Unlock()
	// 这里下面的GetByOIDs也会加锁, 连着加两个锁直接阻塞凉凉

	oid := stdmib.OidIfOperStatus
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

	collectFlow := func() *flowResultWithOid {
		wg := sync.WaitGroup{}
		wg.Add(2)
		// var inVars, outVars []gosnmp.SnmpPDU
		var inVarsWithOid, outVarsWithOid = make(map[string]gosnmp.SnmpPDU, len(ifNamesWithOid)), make(map[string]gosnmp.SnmpPDU, len(ifNamesWithOid))

		go func() {
			defer wg.Done()
			result, err := l.GetByOIDs(inFlowOids)
			if err == nil {
				// inVars = result

				for _, v := range result {
					inVarsWithOid[getOidIndex(v.Name)] = v
				}
			}
		}()
		go func() {
			defer wg.Done()
			result, err := l.GetByOIDs(outFlowOids)
			if err == nil {
				// outVars = result

				for _, v := range result {
					outVarsWithOid[getOidIndex(v.Name)] = v
				}
			}
		}()

		wg.Wait()
		return &flowResultWithOid{
			In:  inVarsWithOid,
			Out: outVarsWithOid,
		}
	}

	l.mu.Unlock() // 先解开锁, 里面的GetByOids会自己加上锁
	res := collectFlow()

	resultWithOid := make(RawNetIfStats, len(ifNamesWithOid))

	for lastOid, ifName := range ifNamesWithOid {
		if onlineWithOid[lastOid] == 1 && notVirIf(ifName) {

			/*
				排查发现这里偶尔会出现空类型断言错误……
			*/
			rawInflowbytes := res.In[lastOid].Value
			if rawInflowbytes == nil {
				continue
			}
			outflowbytes := res.Out[lastOid].Value
			if outflowbytes == nil {
				continue
			}

			resultWithOid[lastOid] = RawNetIfStat{
				IfName:       ifName,
				InFlowBytes:  rawInflowbytes.(uint64),
				OutFlowBytes: outflowbytes.(uint64),
			}
		}
	}
	return resultWithOid, nil
}

/*
GetSystemMetrics 系统指标聚合查询接口

内部直接初始化SystemMetrics结构体，不同协程分别对一个结构体字段进行赋值

这是数据安全的, 不会出现状态竞争; 但Go的内存模型对“非同步的结构体写入”比较敏感, 这里
为了保险，使用了`wg.Wait`来阻塞上一级主协程
*/
func (l *LinuxMonitorV2) GetSystemMetrics() (result *RawSystemMetrics, err error) {
	systemMetrics := &RawSystemMetrics{
		CPUStat:    &RawCPUStat{},
		MemoryStat: &RawMemoryStat{},
		DiskStats:  CalcedDiskStats{},
		NetIfStats: RawNetIfStats{},
		SysUpTime:  0,

		Timestamp: time.Now(),
	}

	wg := sync.WaitGroup{}
	wg.Add(5)

	go func() {
		defer wg.Done()
		if res, err := l.GetCPUStat(); err == nil {
			systemMetrics.CPUStat = res
		} else {
			log.Printf("GetCPUStat error: %v", err)
		}
	}()
	go func() {
		defer wg.Done()
		if res, err := l.GetMemoryStat(); err == nil {
			systemMetrics.MemoryStat = res
		} else {
			log.Printf("GetMemoryStat error: %v", err)
		}
	}()
	go func() {
		defer wg.Done()
		if res, err := l.GetDiskStats(); err == nil {
			systemMetrics.DiskStats = res
		} else {
			log.Printf("GetDiskStats error: %v", err)
		}
	}()
	go func() {
		defer wg.Done()
		if res, err := l.NetIfStats(); err == nil {
			systemMetrics.NetIfStats = res
		} else {
			log.Printf("NetIfInStats error: %v", err)
		}
	}()
	go func() {
		defer wg.Done()
		if res, err := l.GetSysUpTime(); err == nil {
			systemMetrics.SysUpTime = res
		} else {
			log.Printf("GetSysUpTime error: %v", err)
		}
	}()
	wg.Wait()
	// log.Printf("聚合采集查询完毕")
	return systemMetrics, err
}

func NewLinuxMonitorV2(cfg *DTO.AgentConfigDTO) (MonitorV2, error) {
	m := &LinuxMonitorV2{}
	utilities.Left2Right(cfg, m)
	err := m.Connect()
	if err != nil {
		return nil, err
	}
	return m, nil
}
