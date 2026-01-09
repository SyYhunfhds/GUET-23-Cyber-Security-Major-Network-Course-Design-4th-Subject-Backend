package v2

import (
	"backend/DTO"
	"backend/common"
	"backend/entity/models"
	v2 "backend/entity/monitor/v2"
	"backend/utilities"
	"errors"
	"log"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

var (
	MonitorChanCap         = 16
	InitMonitorAfterImport = true
)
var AvailMonitorChan chan v2.MonitorV2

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

type agentConfig struct {
	OSType string

	Id          uint
	Target      string
	Port        uint16
	RWCommunity string `gorm:"column:rwcommunity"`
	ROCommunity string `gorm:"column:rocommunity"`
	Version     uint
}

// MonitorManager 监控器缓存管理器结构体
type MonitorManager struct {
	// mu 读写互斥锁, 高性能读, 写阻塞
	//
	// Go原生的Map无法承受高并发读
	mu    sync.RWMutex
	cache map[agentId]v2.MonitorV2

	AgentCfgChan     chan *DTO.NewAgentDTO
	agentCfgChanSize int

	// 等待无配置时等待时间
	waitWhenNoCfg time.Duration
	// 创建Agent记录时的重试次数
	retries int

	db *gorm.DB
}

func NewMonitorManager(db *gorm.DB) *MonitorManager {
	mm := &MonitorManager{
		cache:            make(map[agentId]v2.MonitorV2),
		db:               db,
		agentCfgChanSize: 16,

		waitWhenNoCfg: time.Second * 5,
		retries:       3,
	}
	mm.AgentCfgChan = make(chan *DTO.NewAgentDTO, mm.agentCfgChanSize)
	return mm
}

func (mm *MonitorManager) Size() int {
	mm.mu.RLock()
	defer mm.mu.RUnlock()
	return len(mm.cache)
}
func (mm *MonitorManager) CreateAgent(req *DTO.NewAgentDTO) (err error) {
	defer func() {
		if err := recover(); err != nil {
			log.Printf("panic: %v", err)
		}
	}()

	var record models.Agent
	utilities.Req2Record(req, &record)
	var res *gorm.DB
	for i := 0; i < mm.retries; i++ {
		res = mm.db.Model(&models.Agent{}).
			Create(&record)
		err = res.Error
		if err == nil {
			break
		}
	}
	if record.Id > 0 {
		// 调用另一个方法创建监视器缓存
		_, _ = mm.GetOrInitById(record.Id)
	}

	return nil
}
func (mm *MonitorManager) AddMonitor() {
	for {
		select {
		case agentCfg := <-mm.AgentCfgChan:
			go func() {
				_ = mm.CreateAgent(agentCfg)
			}()
		default:
			time.Sleep(mm.waitWhenNoCfg)
		}
	}
}
func (mm *MonitorManager) GetAllMonitors() (monitors map[agentId]v2.MonitorV2) {
	mm.mu.RLock()
	defer mm.mu.RUnlock() // 延迟解开读锁

	return mm.cache
}

func (mm *MonitorManager) GetOrInitById(agentId uint) (m v2.MonitorV2, err error) {
	mm.mu.RLock() // 上锁
	m, exists := mm.cache[agentId]
	mm.mu.RUnlock() // 解锁
	if exists {
		return m, nil
	}

	// 没有缓存该接口, 需要初始化
	mm.mu.Lock() // 上锁
	defer mm.mu.Unlock()

	agent := DTO.AgentConfigDTO{}
	result := mm.db.Model(&models.Agent{}).
		Where("id = ?", agentId).
		First(&agent)
	err = result.Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, common.ErrAgentNotFound
		}
	}

	if agent.OSType == "" {
		m = v2.DefaultMonitor(&agent) // 这个方法本身不会创建客户端会话
		if err := m.Connect(); err != nil {
			return nil, common.ErrAgentNotConnect
		}

		probe := func(m v2.MonitorV2) (result any, err error) {
			sysDescr, err := m.GetSysDescr()
			log.Printf("首包探测原始结果为: %v", sysDescr)
			if err != nil {
				log.Printf("首包探测发生异常: %v", err)
				return nil, err
			}
			return sysDescr2sysAlias(sysDescr), nil
		}
		sysAlias, err := probe(m)

		if err != nil {
			return nil, err
		}
		agent.OSType = sysAlias.(string)
	}
	// _ = m.Close() // 这里被注释起来的原因是注销未创建的socket会话会panic
	m, err = v2.NewMonitor(&agent)
	if err != nil {
		return nil, err
	}

	mm.cache[agentId] = m

	return m, err
}

func (mm *MonitorManager) scanAgentConfig() (agents []agentConfig, err error) {
	result := mm.db.Model(&models.Agent{}).
		Scan(&agents)
	err = result.Error
	if err != nil {
		return nil, err
	}

	return agents, nil
}

func (mm *MonitorManager) InitMonitor() (err error) {
	if !InitMonitorAfterImport {
		return nil
	}

	err = nil
	agents, err := mm.scanAgentConfig()
	if err != nil {
		return err
	}
	log.Printf("已完成数据库自扫描, 发现%d个SNMP Agent信息, 准备开始建立MonitorV2缓存", len(agents))
	// log.Printf("Agent配置内容为: %+v", agents)

	for _, agent := range agents {
		log.Printf("正在扫描[%v]号设备……", agent.Id)
		_, err = mm.GetOrInitById(agent.Id)
		if err != nil {
			log.Printf("初始化SNMP Monitor缓存时发生错误: %v", err)
			continue
		}
	}
	log.Printf("已完成SNMP Monitor缓存初始化, 共初始化%d个MonitorV2缓存", len(mm.cache))
	return err
}

func (mm *MonitorManager) Destroy() {
	close(AvailMonitorChan)

	for _, m := range mm.cache {
		if m != nil {
			_ = m.Disconnect()
		}
	}
}
