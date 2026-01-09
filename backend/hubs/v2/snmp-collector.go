package v2

import (
	"backend/entity/models"
	monitorV2 "backend/entity/monitor/v2"
	"backend/tools"
	"log"
	"sync"
	"time"

	"gorm.io/gorm"
)

var ToPersistDataChan chan *monitorV2.CalcedSystemMetrics = nil

// calcCPUStat 计算CPU使用率
func calcCPUStat(prev, curr *monitorV2.RawCPUStat, interval time.Duration) *monitorV2.CalcedCPUStat {
	if prev == nil || curr == nil {
		return nil
	}

	// 计算总的CPU时间差
	prevTotal := prev.RawUser + prev.RawSystem + prev.RawIdle + prev.RawWait + prev.RawKernel + prev.RawInterrupt
	currTotal := curr.RawUser + curr.RawSystem + curr.RawIdle + curr.RawWait + curr.RawKernel + curr.RawInterrupt

	// 计算各项指标的差值
	deltaTotal := float64(currTotal - prevTotal)
	deltaIdle := float64(curr.RawIdle - prev.RawIdle)
	deltaUser := float64(curr.RawUser - prev.RawUser)
	deltaSystem := float64(curr.RawSystem - prev.RawSystem)

	// 计算百分比
	idlePercent := 0.0
	userPercent := 0.0
	systemPercent := 0.0
	usedPercent := 0.0

	if deltaTotal > 0 {
		idlePercent = (deltaIdle / deltaTotal) * 100
		userPercent = (deltaUser / deltaTotal) * 100
		systemPercent = (deltaSystem / deltaTotal) * 100
		usedPercent = ((deltaTotal - deltaIdle) / deltaTotal) * 100
	}

	return &monitorV2.CalcedCPUStat{
		Idle:   idlePercent,
		User:   userPercent,
		System: systemPercent,
		Used:   usedPercent,
	}
}

// calcMemoryStat 计算内存使用率
//
// 由于这个方法只接受一次数据, 所以调用时会丢弃新的数据……
func calcMemoryStat(raw *monitorV2.RawMemoryStat) *monitorV2.CalcedMemoryStat {
	if raw == nil {
		return nil
	}

	// 计算物理内存
	memTotal := raw.TotalReal
	memAvailable := raw.AvailReal
	memUsed := memTotal - memAvailable
	memUsagePercent := 0.0
	if memTotal > 0 {
		memUsagePercent = float64(memUsed) / float64(memTotal) * 100
	}

	// 计算swap内存
	swapTotal := raw.TotalSwap
	swapAvailable := raw.AvailSwap
	swapUsed := swapTotal - swapAvailable
	swapUsagePercent := 0.0
	if swapTotal > 0 {
		swapUsagePercent = float64(swapUsed) / float64(swapTotal) * 100
	}

	return &monitorV2.CalcedMemoryStat{
		Total:            memTotal,
		Used:             memUsed,
		Available:        memAvailable,
		UsagePercent:     memUsagePercent,
		SwapTotal:        swapTotal,
		SwapUsed:         swapUsed,
		SwapAvailable:    swapAvailable,
		SwapUsagePercent: swapUsagePercent,
	}
}

// calcNetIfStats 计算网络接口流量
func calcNetIfStats(prev, curr monitorV2.RawNetIfStats, interval time.Duration) monitorV2.CalcedNetIfStats {
	if prev == nil || curr == nil {
		return nil
	}

	calced := make(monitorV2.CalcedNetIfStats)

	// 遍历所有网络接口
	for ifIndex, currStat := range curr {
		// 查找对应接口的前一时刻数据
		prevStat, exists := prev[ifIndex]
		if !exists {
			continue
		}

		// 计算流量差值
		deltaInBytes := currStat.InFlowBytes - prevStat.InFlowBytes
		deltaOutBytes := currStat.OutFlowBytes - prevStat.OutFlowBytes

		// 计算每秒字节数
		durationSecs := interval.Seconds()
		inBps := float64(deltaInBytes) * 8 / durationSecs   // 转换为bps
		outBps := float64(deltaOutBytes) * 8 / durationSecs // 转换为bps

		calced[currStat.IfName] = monitorV2.CalcedNetIfStat{
			IfName: currStat.IfName,
			InBps:  inBps,
			OutBps: outBps,
		}
	}

	return calced
}

type SNMPPersistor struct {
	chanSize int

	db *gorm.DB

	saveInterval      time.Duration
	saveBatchMaxSize  int
	saveThresholdSize int
	arrayCache        []*monitorV2.CalcedSystemMetrics

	// PusherChanSize 实时采集信息推送管道大小(目前是写死的)
	PusherChanSize int

	quit chan bool
}

func NewSNMPPersistor(appCtx *tools.AppContext) *SNMPPersistor {
	persistor := &SNMPPersistor{
		chanSize: 512,
		db:       appCtx.DB,

		saveInterval:      time.Second * 5,
		saveBatchMaxSize:  128,
		saveThresholdSize: 32,

		PusherChanSize: 32,

		quit: make(chan bool, 1),
	}
	ToPersistDataChan = make(chan *monitorV2.CalcedSystemMetrics, persistor.chanSize)
	MetricPusherChan = make(chan MetricMsg, persistor.PusherChanSize)
	persistor.arrayCache = make([]*monitorV2.CalcedSystemMetrics, 0, 128)
	return persistor
}
func (persistor *SNMPPersistor) AtomicPersist(data *monitorV2.CalcedSystemMetrics) {
	err := persistor.db.Model(&models.MetricLogV2{}).Create(
		&models.MetricLogV2{
			Metadata:  *data,
			CreatedAt: data.Timestamp,
		})
	if err != nil {
		log.Printf("Failed to save metricV2 log: %v", err)
		return
	}
	// log.Printf("Saved metricV2 log")
}
func (persistor *SNMPPersistor) AtomicBatchSave(data []*monitorV2.CalcedSystemMetrics) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Metricv2持久化失败并触发Panic: %v", r)
		}
	}()

	var metricLogs = make([]models.MetricLogV2, len(data))
	for i, data := range data {
		metricLogs[i] = models.MetricLogV2{
			AgentId: data.AgentId,

			Metadata:  *data,
			CreatedAt: data.Timestamp,
		}
	}
	if res := persistor.db.CreateInBatches(metricLogs, len(metricLogs)); res.Error != nil {
		log.Fatalf("Failed to save metricV2 log: %#v", res.Error)
		return
	}
}
func (persistor *SNMPPersistor) RunPersistor() {
	ticker := time.NewTicker(persistor.saveInterval)
	defer func() {
		ticker.Stop()
	}()
	// log.Printf("数据持久化协程已启动")

	for {

		select {
		case data := <-ToPersistDataChan:
			// log.Printf("[%v]数据持久化协程正在运行, 当前管道内有%d条数据 [轮询触发]", time.Now().Format("2006-01-02 15:04:05"), len(ToPersistDataChan))
			persistor.arrayCache = append(persistor.arrayCache, data)
			MetricPusherChan <- data

			if len(persistor.arrayCache) >= 4 {
				persistor.AtomicBatchSave(persistor.arrayCache)
				persistor.arrayCache = nil // 清空
			}

		case <-ticker.C:
			if len(persistor.arrayCache) > 0 {
				persistor.AtomicBatchSave(persistor.arrayCache)
				persistor.arrayCache = nil
			}
		case <-persistor.quit:
			// m is the monitor
			return
		}
	}
}
func (persistor *SNMPPersistor) Stop() {
	if persistor == nil {
		log.Printf("SNMPPersistor实例未初始化")
		return
	}

	persistor.quit <- true
}
func (persistor *SNMPPersistor) Restart() {
	// persistor.Stop()
	persistor.RunPersistor()
}

// SNMPCollectorHub 异步采集服务管理器
type SNMPCollectorHub struct {
	// Base

	mu     sync.RWMutex
	agents map[agentId]*SNMPCollector

	TobeAnalyzedChan chan *monitorV2.CalcedSystemMetrics
}

func NewCollectorHub(analyzeChan chan *monitorV2.CalcedSystemMetrics) *SNMPCollectorHub {
	hub := &SNMPCollectorHub{
		// Base: *NewBase(appCtx, 512),
		// analyzeChanSize: analyzeChanSize,
		TobeAnalyzedChan: analyzeChan,
	}
	return hub
}
func (collect *SNMPCollectorHub) Size() int {
	collect.mu.RLock()
	defer collect.mu.RUnlock()

	return len(collect.agents)
}

func (collect *SNMPCollectorHub) Init() {
	// ToPersistDataChan = make(chan *monitorV2.CalcedSystemMetrics, collect.chanSize)
	collect.agents = make(map[agentId]*SNMPCollector, 16)
}
func (collect *SNMPCollectorHub) IsAgentRunning(agentId uint) bool {
	collect.mu.RLock()
	defer collect.mu.RUnlock()

	_, exists := collect.agents[agentId]
	return exists
}
func (collect *SNMPCollectorHub) StartAgent(
	agentId uint, interval time.Duration, m monitorV2.MonitorV2,
) {
	collect.mu.Lock()
	defer collect.mu.Unlock()

	collector := NewSNMPCollector(m, interval, agentId, collect.TobeAnalyzedChan)

	/*
		panic: assignment to entry in nil map
	*/

	collect.agents[agentId] = collector
	go collector.AtomicCollector(ToPersistDataChan)
}
func (collect *SNMPCollectorHub) StopAgent(agentId uint) {
	collect.mu.Lock()
	defer collect.mu.Unlock()

	collect.agents[agentId].Stop()
	delete(collect.agents, agentId)
}
func (collect *SNMPCollectorHub) Stop() {
	if ToPersistDataChan == nil {
		log.Printf("ToPersistDataChan未初始化")
		return
	}
	if collect == nil {
		log.Printf("SNMPCollectorHub实例未初始化")
		return
	}

	close(ToPersistDataChan)

	collect.mu.Lock()
	defer collect.mu.Unlock()
	for agentId, collector := range collect.agents {
		collector.Stop()
		delete(collect.agents, agentId)
	}
}

type SNMPCollector struct {
	// 这些是一些辅助标记

	MonitorId agentId

	Monitor  monitorV2.MonitorV2
	LastData *monitorV2.RawSystemMetrics
	Interval time.Duration

	// 传给Analyzer做告警分析
	tobeAnalyzedChan chan *monitorV2.CalcedSystemMetrics

	wg   sync.WaitGroup
	quit chan bool
}

func NewSNMPCollector(
	m monitorV2.MonitorV2, interval time.Duration, id agentId,
	tobeAnalyzedChan chan *monitorV2.CalcedSystemMetrics,

) *SNMPCollector {
	return &SNMPCollector{
		MonitorId: id,

		Monitor:  m,
		Interval: interval,

		// wg :      sync.WaitGroup{},
		quit:             make(chan bool, 1),
		tobeAnalyzedChan: tobeAnalyzedChan, // 单通道处理
	}
}
func (collect *SNMPCollector) Stop() {
	collect.quit <- true
}
func (collect *SNMPCollector) calcSystemMetrics(
	nowRawData *monitorV2.RawSystemMetrics, LastRawData *monitorV2.RawSystemMetrics,
) *monitorV2.CalcedSystemMetrics {
	if nowRawData == nil || LastRawData == nil {
		log.Fatalf("SNMP采集数据为空, 具体数据分别为:%+v\n和\n%+v", nowRawData, LastRawData)

		return &monitorV2.CalcedSystemMetrics{}
	}

	calcedMetrics := &monitorV2.CalcedSystemMetrics{
		CPUStat:    calcCPUStat(LastRawData.CPUStat, nowRawData.CPUStat, collect.Interval),
		MemoryStat: calcMemoryStat(nowRawData.MemoryStat),
		NetIfStats: calcNetIfStats(LastRawData.NetIfStats, nowRawData.NetIfStats, collect.Interval),
		DiskStats:  nowRawData.DiskStats,
		SysUptime:  nowRawData.SysUpTime,
		Timestamp:  time.Now(),
	}

	return calcedMetrics
}
func (collect *SNMPCollector) AtomicCollector(
	ch chan *monitorV2.CalcedSystemMetrics,
) {
	ticker := time.NewTicker(collect.Interval)
	_ = collect.Monitor.Connect()

	count := 0 // 首次运行时的上次数据为空, 直接传给后面的函数会抛出空指针异常
	// 这边加个小补丁

	defer func() {
		ticker.Stop()
	}()

	for {
		select {
		case <-ticker.C:
			rawData, err := collect.Monitor.GetSystemMetrics()
			if err != nil {
				rawData = collect.LastData
			}

			if count == 0 {
				collect.LastData = rawData
				count++
				continue
			}

			processedData := collect.calcSystemMetrics(rawData, collect.LastData)
			processedData.AgentId = collect.MonitorId
			// log.Printf("于%v时计算得到的瞬时数据:%#v", Buffer.Timestamp, Buffer)
			ch <- processedData
			collect.tobeAnalyzedChan <- processedData // 把数据写进去一份
			collect.LastData = rawData

			count++
		case <-collect.quit:
			return
		}
	}
}
func (collect *SNMPCollector) SetInterval(interval time.Duration) {
	if collect.Interval == interval {
		return
	} else {
		collect.Interval = interval
		collect.quit <- true                          // 协程会自己退出的
		go collect.AtomicCollector(ToPersistDataChan) // 重启协程
	}
}
