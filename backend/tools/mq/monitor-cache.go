package mq

import (
	"backend/DTO"
	"backend/common"
	"backend/entity/models"
	"backend/entity/monitor/v1"
	"errors"
	"log"
	"strings"
	"sync"

	"gorm.io/gorm"
)

type SimpleSnmpTarget struct {
	Id     uint   `json:"id" binding:"required"`
	Target string `json:"target" binding:"required"`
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

var (
	MonitorChanCap         = 16
	InitMonitorAfterImport = true
)

type agentId = uint

// MonitorManagerCls 监控器缓存管理器结构体
type MonitorManagerCls struct {
	// mu 读写互斥锁, 高性能读, 写阻塞
	//
	// Go原生的Map无法承受高并发读
	mu    sync.RWMutex
	cache map[agentId]v1.Monitor

	db *gorm.DB
}

var MonitorManager *MonitorManagerCls

func InitMonitorManager(db *gorm.DB) {
	MonitorManager = NewMonitorManager(db)
}

var AvailMonitorChan chan v1.Monitor

func NewMonitorManager(db *gorm.DB) *MonitorManagerCls {
	if AvailMonitorChan == nil {
		AvailMonitorChan = make(chan v1.Monitor, MonitorChanCap)
	}
	return &MonitorManagerCls{
		cache: make(map[agentId]v1.Monitor),
		db:    db,
	}
}

func (mm *MonitorManagerCls) Size() int {
	mm.mu.RLock()
	defer mm.mu.RUnlock()
	return len(mm.cache)
}
func (mm *MonitorManagerCls) GetOrInitById(id uint) (m v1.Monitor, err error) {
	mm.mu.RLock() // 上锁
	m, exists := mm.cache[id]
	mm.mu.RUnlock() // 解锁
	if exists {
		return m, nil
	}

	// 没有缓存该接口, 需要初始化
	mm.mu.Lock() // 上锁
	defer mm.mu.Unlock()

	agent := DTO.AgentConfigDTO{}
	result := mm.db.Model(&models.Agent{}).
		Where("id = ?", id).
		First(&agent)
	err = result.Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, common.ErrAgentNotFound
		}
	}

	if agent.OSType == "" {
		m = v1.DefaultMonitor(&agent)
		probe := func(m v1.Monitor) (result any, err error) {
			sysDescr, err := m.GetSysDescr()
			if err != nil {
				return nil, err
			}
			return sysDescr2sysAlias(*sysDescr), nil
		}
		sysAlias, err := probe(m)

		if err != nil {
			return nil, err
		}
		agent.OSType = sysAlias.(string)
	}
	// _ = m.Close()
	m, err = v1.NewMonitor(&agent)
	if err != nil {
		return nil, err
	}

	mm.cache[id] = m

	return m, err
}
func (mm *MonitorManagerCls) GetOrInit(req *SimpleSnmpTarget) (m v1.Monitor, err error) {
	mm.mu.RLock() // 上锁
	m, exists := mm.cache[req.Id]
	mm.mu.RUnlock() // 解锁
	if exists {
		return m, nil
	}

	// 没有缓存该接口, 需要初始化
	mm.mu.Lock() // 上锁
	defer mm.mu.Unlock()

	var agent DTO.AgentConfigDTO
	result := mm.db.Model(&models.Agent{}).
		Where("id = ? AND target = ?", req.Id, req.Target).
		First(&agent)
	err = result.Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, common.ErrAgentNotFound
		}
	}

	if agent.OSType == "" {
		m = v1.DefaultMonitor(&agent)
		probe := func(m v1.Monitor) (result any, err error) {
			sysDescr, err := m.GetSysDescr()
			if err != nil {
				return nil, err
			}
			return sysDescr2sysAlias(*sysDescr), nil
		}
		sysAlias, err := probe(m)

		if err != nil {
			return nil, err
		}
		agent.OSType = sysAlias.(string)
	}
	// _ = m.Close()
	m, err = v1.NewMonitor(&agent)
	if err != nil {
		return nil, err
	}

	mm.cache[req.Id] = m

	return m, err
}
func (mm *MonitorManagerCls) GetAllMonitors() (monitors map[agentId]v1.Monitor) {
	mm.mu.RLock()
	defer mm.mu.RUnlock() // 延迟解开读锁

	return mm.cache
}

func (mm *MonitorManagerCls) scanAgentConfig() (agents []agentConfig, err error) {
	result := mm.db.Model(&models.Agent{}).
		Scan(&agents)
	err = result.Error
	if err != nil {
		return nil, err
	}

	return agents, nil
}
func (mm *MonitorManagerCls) InitMonitor() (err error) {
	if !InitMonitorAfterImport {
		return nil
	}

	agents, err := mm.scanAgentConfig()
	if err != nil {
		return err
	}
	log.Printf("已完成数据库自扫描, 发现%d个SNMP Agent信息, 准备开始建立Monitor缓存", len(agents))
	// log.Printf("Agent配置内容为: %+v", agents)

	for _, agent := range agents {
		_, err := mm.GetOrInitById(agent.Id)
		if err != nil {
			return err
		}
	}
	log.Printf("已完成SNMP Monitor缓存初始化, 共初始化%d个Monitor缓存", len(mm.cache))
	return nil
}

func (mm *MonitorManagerCls) Destroy() {
	close(AvailMonitorChan)

	for _, m := range mm.cache {
		if m != nil {
			_ = m.Close()
		}
	}
}
