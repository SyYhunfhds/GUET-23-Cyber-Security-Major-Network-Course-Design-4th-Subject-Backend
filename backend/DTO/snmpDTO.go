package DTO

import (
	"math"
	"time"
)

type UsmSecurityParamsDTO struct {
	UsmUser           *string `json:"usm_user" binding:"omitempty"`
	UsmAuthProtocol   *string `json:"usm_auth_protocol" binding:"omitempty"`
	UsmAuthPassphrase *string `json:"usm_auth_password" binding:"omitempty"`
	UsmPrivProtocol   *string `json:"usm_priv_protocol" binding:"omitempty"`
	UsmPrivPassphrase *string `json:"usm_priv_password" binding:"omitempty"`
}

type NewAgentDTO struct {
	OSType      string `json:"os_type" binding:"omitempty"`
	Target      string `json:"address" binding:"required"`
	Port        uint16 `json:"port" binding:"omitempty"`
	RWCommunity string `json:"rw_community" binding:"required"`
	ROCommunity string `json:"ro_community" binding:"required"`
	Version     uint   `json:"snmp_version" binding:"omitempty"`

	UsmSecurityParamsDTO
}

func (obj *NewAgentDTO) PostInit() {
	if obj.Port == 0 {
		obj.Port = 161
	}
	if obj.Version == 0 {
		obj.Version = 2
	}
	if obj.RWCommunity == "" {
		obj.RWCommunity = "public"
	}
	if obj.ROCommunity == "" {
		obj.ROCommunity = "public"
	}
}

type AgentConfigDTO struct {
	OSType string

	Target      string
	Port        uint16
	RWCommunity string `gorm:"column:rwcommunity"`
	ROCommunity string `gorm:"column:rocommunity"`
	Version     uint
}

type PageDTO struct {
	PageNum  uint `json:"page_num" binding:"omitempty"`
	PageSize int  `json:"page_size" binding:"omitempty"`
}

func (obj *PageDTO) PostInit() {
	if obj.PageNum <= 0 {
		obj.PageNum = 1
	}
	if obj.PageSize <= 0 {
		obj.PageSize = 20
	}
}

type CursorDTO struct {
	Id        uint `json:"id" binding:"omitempty"`
	FetchSize int  `json:"fetch_size" binding:"omitempty"`
}

func (obj *CursorDTO) PostInit() {
	if obj.FetchSize <= 0 {
		obj.FetchSize = 20
	}
	if obj.Id <= 0 {
		obj.Id = math.MaxInt
	}
}

// SimpleAgentDTO 用于Agent列表渲染
type SimpleAgentDTO struct {
	Id     uint   `json:"id"`
	Target string `json:"target"`
	OSType string `json:"os_type"`

	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}
type HistoryReqCore struct {
	// FromWhen 表示获取在此时时间点之后的数据, 默认为一天之后
	FromWhen time.Time `json:"from_when" binding:"omitempty"`
	// ToWhen 表示获取在此时时间点之前的数据, 默认为无限久之后
	ToWhen time.Time `json:"to_when" binding:"omitempty"`

	// MaxRecords 表示最多返回多少条数据, 默认为1000
	MaxRecords int `json:"max_records" binding:"omitempty"`
}

// HistoryReq 用于获取历史数据的请求DTO
type HistoryReq struct {
	HistoryReqCore
	AgentId   uint   `json:"agent_id" binding:"omitempty"`   // 暂时不启用
	AgentAddr string `json:"agent_addr" binding:"omitempty"` // 暂时不启用
}

func (obj *HistoryReq) PostInit() {
	if obj.MaxRecords <= 0 {
		obj.MaxRecords = 1000
	}
	if obj.FromWhen.IsZero() {
		obj.FromWhen = time.Now().Add(-time.Minute)
	}
	if obj.ToWhen.IsZero() {
		obj.ToWhen = time.Now().Add(time.Hour * 24)
	}
}
