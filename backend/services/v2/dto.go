package v2

import "time"

type HistoryReq struct {
	AgentId uint `form:"agent_id" json:"agent_id" binding:"omitempty"`

	FromWhen time.Time `form:"from_when" json:"from_when" binding:"omitempty"`
	ToWhen   time.Time `form:"to_when" json:"to_when" binding:"omitempty"`

	Limit int `form:"limit" json:"limit" binding:"omitempty"`
}

func (req *HistoryReq) PostInit() {
	if req.FromWhen.IsZero() {
		req.FromWhen = time.Now().Add(-time.Minute)
	}
	if req.ToWhen.IsZero() {
		req.ToWhen = time.Now().Add(time.Hour * 24)
	}
	if req.Limit <= 0 {
		req.Limit = 100
	}
}
