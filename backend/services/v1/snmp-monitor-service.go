package v1

import (
	"backend/DTO"
	"backend/common"
	"backend/entity/models"
	"backend/entity/monitor/v1"
	"backend/utilities"
	"errors"
	"log"
	"strings"
	"time"

	"gorm.io/gorm"
)

var (
	ErrActionCodeNotSupport = errors.New("不支持该SNMP动作")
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

type SnmpHandler func(m v1.Monitor) (result any, err error)

var defaultActionFunc = func(m v1.Monitor) (result any, err error) {
	return result, err
}
var actionRegistry = map[string]SnmpHandler{
	"sys_info": func(m v1.Monitor) (result any, err error) {
		sysDescr, err := m.GetSysDescr()
		if err != nil {
			return nil, err
		}
		return sysDescr2sysAlias(*sysDescr), nil
	},
	"sys_has_running": func(m v1.Monitor) (result any, err error) {
		return m.GetSysUpTime()
	},
	"cpu_usage": func(m v1.Monitor) (result any, err error) {
		return m.GetCPUStats()
	},
	"memory_usage": func(m v1.Monitor) (result any, err error) {
		return m.GetMemoryStats()
	},
	"network_flow_stats": func(m v1.Monitor) (result any, err error) {
		return m.GetIfStats()
	},
	"disk_stats": func(m v1.Monitor) (result any, err error) {
		return m.GetDiskStats()
	},
	"system_overview": func(m v1.Monitor) (result any, err error) {
		return m.GetMetrics()
	},
}
var AvailActions = make([]string, len(actionRegistry))

// collectAvailableActions 收集可执行的SNMP动作
//
// 之后访问services.AvailActions即可获取可执行的动作列表
func collectAvailableActions() {
	i := 0
	for k, _ := range actionRegistry {
		AvailActions[i] = k
		i++
	}
}

type SimpleSnmpTarget struct {
	Id     uint   `json:"id" binding:"required"`
	Target string `json:"target" binding:"required"`
}
type SnmpAction struct {
	SimpleSnmpTarget
	// Intent Snmp动作意图
	Intent string `json:"intent" binding:"omitempty"`
	// Code Snmp动作代码
	Code string `json:"code" binding:"required"`
	// Value 如果要设置新的值, 就给Value赋值
	Value any `json:"value" binding:"omitempty"`
}

type SnmpMonitorService struct {
	timeout time.Duration

	db *gorm.DB

	// agentConf *DTO.AgentConfigDTO
	// monitor.Monitor
}

func NewSnmpMonitorService(db *gorm.DB) *SnmpMonitorService {
	return &SnmpMonitorService{
		db:      db,
		timeout: 3 * time.Second,
	}
}
func (sms *SnmpMonitorService) GenerateMonitor(req *SnmpAction) (m v1.Monitor, err error) {
	var agent DTO.AgentConfigDTO
	result := sms.db.Model(&models.Agent{}).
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
		probe := actionRegistry["sys_info"]
		sysAlias, err := probe(m)

		if err != nil {
			return nil, err
		}
		agent.OSType = sysAlias.(string)
	}
	m, err = v1.NewMonitor(&agent)
	if err != nil {
		return nil, err
	}

	return m, nil
}

// Probe 用于探测Agent是否在线
func (sms *SnmpMonitorService) Probe(req DTO.NewAgentDTO) (msg string, err error) {
	agentCfg := DTO.AgentConfigDTO{}
	utilities.Left2Right(req, &agentCfg)

	m := v1.DefaultMonitor(&agentCfg)
	var sysDescr *string

	if err = m.Connect(); err != nil {
		return "", err
	}
	defer func(m v1.Monitor) {
		_ = m.Close()
	}(m) // 记得回收资源
	if sysDescr, err = m.GetSysDescr(); err != nil {
		return "", err
	}

	return sysDescr2sysAlias(*sysDescr), nil
}

// Act 用于执行SNMP动作
func (sms *SnmpMonitorService) Act(action *SnmpAction, m v1.Monitor) (result any, err error) {
	handler, exists := actionRegistry[action.Code]
	if !exists {
		return nil, ErrActionCodeNotSupport
	}

	result, err = handler(m)

	return result, err
}

func (sms *SnmpMonitorService) MetricLogV1(record *models.SystemMetrics, m v1.Monitor) (err error) {
	err = sms.db.Model(&models.MetricLog{}).
		Create(&models.MetricLog{
			Target:    m.GetTarget(),
			Port:      m.GetPort(),
			OSType:    m.GetOSType(),
			Metadata:  *record,
			CreatedAt: time.Now(),
		}).Error
	if err != nil {
		log.Fatalf("轮询采集日志记录失败: %v", err)
	}
	log.Printf("轮询采集日志记录成功\n")

	return nil
}

func (sms *SnmpMonitorService) GetHistoryMetrics(req *DTO.HistoryReq) (result []models.MetricLog, err error) {
	res := sms.db.Model(&models.MetricLog{}).
		Order("created_at desc").
		Where("created_at between ? and ?", req.FromWhen, req.ToWhen).
		Limit(req.MaxRecords).
		Scan(&result)
	err = res.Error

	return result, err
}
