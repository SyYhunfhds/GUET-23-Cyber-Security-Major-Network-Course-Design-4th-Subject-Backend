package forLLM

import (
	"backend/entity/models"

	"gorm.io/gorm"
)

type SimplestAgentInfo struct {
	Id     uint   `gorm:"column:id" json:"agent_id"`
	Host   string `gorm:"column:target" json:"host"`
	OSType string `gorm:"column:os_type" json:"os_type"`
}

type AgentMgrService struct {
	db *gorm.DB
}

func NewAgentMgrService(db *gorm.DB) *AgentMgrService {
	return &AgentMgrService{
		db: db,
	}
}

/*
GetAgentList 获取所有已探测的Agent

参考返回(已进行JSON序列化):

[
{"id":14,"host":"192.168.100.133","os_type":"linux"},
{"id":15,"host":"192.168.100.135","os_type":"windows"}
]
*/
func (ams *AgentMgrService) GetAgentList() (agents []SimplestAgentInfo, err error) {
	err = ams.db.Model(&models.Agent{}).
		Select("id, target, os_type").
		Where("os_type != ?", ""). // 过滤没有被探测出来的
		Scan(&agents).Error
	if err != nil {
		return nil, err
	}

	return agents, nil
}
