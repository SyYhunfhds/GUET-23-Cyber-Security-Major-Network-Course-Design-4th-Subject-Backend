package v1

import (
	"backend/DTO"
	"backend/entity/models"
	"backend/utilities"
	"errors"

	"gorm.io/gorm"
)

type AgentManagementService struct {
	db *gorm.DB
}

func NewAgentManagementService(db *gorm.DB) *AgentManagementService {
	return &AgentManagementService{
		db: db,
	}
}

func (ams *AgentManagementService) CreateAgent(req *DTO.NewAgentDTO) (err error) {
	var record models.Agent
	utilities.Req2Record(req, &record)

	err = ams.db.Model(&models.Agent{}).
		Create(&record).Error
	return err
}

func (ams *AgentManagementService) GetFullAgentById(Id uint) (agent *models.Agent, err error) {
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

func (ams *AgentManagementService) GetAgentList(req *DTO.PageDTO) (agents []DTO.SimpleAgentDTO, err error) {

	return nil, nil
}
func (ams *AgentManagementService) GetAgentListByCursorId(req *DTO.CursorDTO) (agents []DTO.SimpleAgentDTO, err error) {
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
