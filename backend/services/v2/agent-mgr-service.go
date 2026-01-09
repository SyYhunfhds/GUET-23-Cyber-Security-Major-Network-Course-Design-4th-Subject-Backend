package v2

import (
	"backend/DTO"
	"backend/entity/models"
	"backend/utilities"
	"errors"

	"gorm.io/gorm"
)

type AgentMgrService struct {
	db *gorm.DB
}

func NewAgentMgrService(db *gorm.DB) *AgentMgrService {
	return &AgentMgrService{
		db: db,
	}
}

func (ams *AgentMgrService) CreateAgent(req *DTO.NewAgentDTO) (err error) {
	var record models.Agent
	utilities.Req2Record(req, &record)

	err = ams.db.Model(&models.Agent{}).
		Create(&record).Error
	return err
}
func (ams *AgentMgrService) GetAgentById(Id uint) (agent *models.Agent, err error) {
	result := ams.db.Model(&models.Agent{}).
		Where("id = ?", Id).
		First(&agent)
	err = result.Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return agent, nil
}
func (ams *AgentMgrService) GetAgentListByCursorId(req *DTO.CursorDTO) (agents []DTO.SimpleAgentDTO, err error) {
	result := ams.db.Model(&models.Agent{}).
		Order("id desc, created_at desc").
		Where("id < ?", req.Id).
		Limit(req.FetchSize).
		Scan(&agents)
	err = result.Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return []DTO.SimpleAgentDTO{}, nil
		}
		return nil, err
	}
	return agents, nil
}
