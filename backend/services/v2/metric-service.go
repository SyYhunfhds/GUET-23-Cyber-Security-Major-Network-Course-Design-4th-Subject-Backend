package v2

import (
	"backend/entity/models"
	monitorV2 "backend/entity/monitor/v2"

	"gorm.io/gorm"
)

type MetricService struct {
	db *gorm.DB
}

func NewMetricService(db *gorm.DB) *MetricService {
	return &MetricService{
		db: db,
	}
}

func (ms *MetricService) GetHistoryMetric(req *HistoryReq) (any, error) {
	/*
		defer func() {
				if err := recover(); err != nil {
					log.Fatalf("panic: %v", err)
				}
			}()
	*/

	var result []*monitorV2.CalcedSystemMetrics

	res := ms.db.Model(&models.MetricLogV2{}).
		Select("metadata").
		Order("created_at DESC").
		Where("agent_id = ?", req.AgentId).
		Where("created_at between ? AND ?", req.FromWhen, req.ToWhen).
		Limit(req.Limit).
		Scan(&result)
	err := res.Error

	return monitorV2.ToChartMetrics(result), err
}
