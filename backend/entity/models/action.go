package models

import (
	"database/sql/driver"
	"encoding/json"
	"sync"
	"time"
)

type ActionResult struct {
	// 这里用interface关键字是为了让属性混着方法写起来更符合Go语法
	mu     sync.RWMutex
	Result map[string]any // 兼容多个动作的返回值

	Errors map[string]string // 如果原子任务出现异常, 可以放在这里; ActionCode作为键名
}

func NewActionResult() *ActionResult {
	return &ActionResult{
		Result: make(map[string]any),
		Errors: make(map[string]string),
	}
}
func (ar *ActionResult) Scan(value any) error {
	return json.Unmarshal(value.([]byte), ar)
}
func (ar *ActionResult) Value() (driver.Value, error) {
	return json.Marshal(ar)
}

type Job struct {
	Id        uint `gorm:"primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time

	AgentId           uint
	UUID              string     `gorm:"unique;type:varchar(36)"`
	SpecializedAction string     `gorm:"column:specialized_action;type:varchar(12)"`
	ActionCode        actionCode `gorm:"column:action_code;serializer:json"`

	Intent string `gorm:"type:TEXT"`
	// Interval time.Duration // 采集间隔
	// Lasting  time.Duration // 采集持续时间

	OIDs strArray `gorm:"column:oids;serializer:json"`

	State *int `gorm:"type:int;default:0"`

	Result ActionResult `gorm:"serializer:json"`
}
type anyArray []any

func (aa *anyArray) Scan(value any) error {
	return json.Unmarshal(value.([]byte), aa)
}
func (aa anyArray) Value() (driver.Value, error) {
	return json.Marshal(aa)
}

type strArray []string

func (sa *strArray) Scan(value any) error {
	return json.Unmarshal(value.([]byte), sa)
}
func (sa strArray) Value() (driver.Value, error) {
	return json.Marshal(sa)
}

type actionCode []string

func (ac *actionCode) Scan(value any) error {
	return json.Unmarshal(value.([]byte), ac)
}
func (ac actionCode) Value() (driver.Value, error) {
	return json.Marshal(ac)
}
