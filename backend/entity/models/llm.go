package models

import (
	"time"
)

type Message struct {
	ID uint `gorm:"column:id;primaryKey;autoincrement"`
	// ChatID 对话历史ID(UUID)
	ChatID string `gorm:"column:chat_id;type:varchar(36)"`
	// Role 角色 可选值有system, human, ai和backend(表示程序返回而非系统提示词)
	Role    *string `gorm:"column:role;default:human;type:varchar(12)"`
	Content string  `gorm:"column:content;type:text"`

	// 【2025年12月25日 21:18:54】新增字段
	// Type 对话角色
	Type string `gorm:"column:type;comment:对话角色"`

	// Token 消息预计花费的Token数目
	Token int `gorm:"column:token;comment:消息预计消耗的Token数(从Channel通道出来之后由worker进行计算)"`

	CreatedAt time.Time `gorm:"column:created_at"`
}
