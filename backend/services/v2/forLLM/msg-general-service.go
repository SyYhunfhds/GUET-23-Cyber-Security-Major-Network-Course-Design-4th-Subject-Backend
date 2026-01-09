package forLLM

import (
	"backend/common"
	"backend/entity/models"
	"backend/pkg/tokenizer"
	"log"
	"math"
	"runtime/debug"
	"slices"
	"time"

	"errors"

	"github.com/tmc/langchaingo/llms"
	"gorm.io/gorm"
)

const chatMessageTypeHuman = string(llms.ChatMessageTypeHuman)
const chatMessageTypeAI = string(llms.ChatMessageTypeAI)
const chatMessageTypeSystem = string(llms.ChatMessageTypeSystem)

var (
	ErrEmptyContext = errors.New("没有可用的上下文")
)

type HistoryMsgReq struct {
	MessageID uint   `form:"message_id" json:"message_id" binding:"omitempty"`
	ChatID    string `form:"chat_id" json:"chat_id" binding:"required" gorm:"column:chat_id;type:varchar(36)"`
	Size      int    `form:"size" json:"size" binding:"omitempty"`
}

func (req *HistoryMsgReq) PostInit() {
	if req.MessageID <= 0 {
		req.MessageID = math.MaxUint32
	}

	if req.Size <= 0 {
		req.Size = common.FetchMaxSize
	}
}

type SimpleMessage struct {
	MessageID uint `json:"message_id" gorm:"column:id;"`

	ChatID string `json:"chat_id" gorm:"column:chat_id;type:varchar(36)"`
	// Role 对话角色, 实际上对应数据库中的Type字段, 也就是llms.ChatMessageType
	Role    string `json:"role" gorm:"column:type;type:varchar(12)"`
	Content string `json:"content" gorm:"column:content;type:text"`

	// Token 消息预计花费的Token数目(调试用)
	Token int `json:"token" gorm:"column:token;comment:消息预计消耗的Token数(从Channel通道出来之后由worker进行计算)"`
	// Timestamp 消息时间戳, 实际上对应数据库中的created_at字段
	Timestamp time.Time `json:"timestamp" gorm:"column:created_at"`
}

type ChatListReq struct {
	// Page 页码, 默认为1
	Page int `form:"page" json:"page" binding:"omitempty"`
	// Size 每页数量, 默认为20
	Size int `form:"size" json:"size" binding:"omitempty"`

	// MaxTitleLength 最大标题长度, 默认且最高为50
	MaxTitleLength int `form:"max_title_length" json:"max_title_length" binding:"omitempty"`
}

func (req *ChatListReq) PostInit() {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size <= 0 {
		req.Size = 20
	}
	if req.MaxTitleLength <= 0 || req.MaxTitleLength > 50 {
		req.MaxTitleLength = 50
	}
}

type SimpleChat struct {
	ChatID string `json:"chat_id" gorm:"column:chat_id;type:varchar(36)"`
	// Title 对话标题(实际上就是对话历史里的第一条内容)
	Title     string `json:"title" gorm:"column:content;type:text"`
	CreatedAt string `json:"created_at" gorm:"column:min_time"`
}

type MessageService struct {
	db *gorm.DB
}

func NewMessageService(db *gorm.DB) *MessageService {
	return &MessageService{
		db: db,
	}
}

func (msg *MessageService) GetHistoryWithSystemPrompt(chatID string, budget int) (res []llms.MessageContent, err error) {
	res = []llms.MessageContent{}

	subQuery := msg.db.Model(&models.Message{}).
		Order("created_at desc").
		Where("type != ?",
			"", // 检索包括systemPrompt在内的对话历史
		).
		Where("chat_id = ?", chatID).
		Limit(common.FetchMaxSize)

	rows, err := msg.db.Table("(?) as sub", subQuery).
		// Order("created_at asc"). // 不需要从旧到新的升序时间戳, 因为要进行上下文截断
		Select("type, content"). // 只查找这两个字段
		Rows()
	if err != nil {
		return res, err
	} else if rows == nil {
		return res, ErrEmptyContext
	}

	defer func() {
		if err = rows.Close(); err != nil {
			log.Printf("为%v对话检索生成上下文后, 在关闭扫描对象时发生错误", chatID)
		}
	}()

	currentToken := 0
	for rows.Next() {
		var role, content string
		err := rows.Scan(&role, &content)
		if err != nil {
			log.Printf("为%v对话检索生成上下文, 在扫描结果时发生错误", chatID)
			return res, err
		}

		msgToken := tokenizer.GetTokenCount(content)
		currentToken += msgToken
		if currentToken > budget {
			break
		}
		res = append(res, llms.TextParts(
			llms.ChatMessageType(role),
			content,
		))
	}

	slices.Reverse(res) // 反转列表

	return res, nil
}

func (msg *MessageService) GetHistoryMessages(req *HistoryMsgReq) (res []SimpleMessage, err error) {
	res = []SimpleMessage{}

	req.PostInit() // 再次重置参数

	// log.Printf("历史消息查询逻辑接收到请求: %#v", req)

	subQuery := msg.db.Model(&models.Message{}).
		Order("created_at desc").
		Where("type = ? or type = ?",
			chatMessageTypeHuman, chatMessageTypeAI,
		).
		Where("chat_id = ? AND id < ?", req.ChatID, req.MessageID).
		Limit(req.Size)

	ormSQL := msg.db.Table("(?) as sub", subQuery).
		Order("created_at asc") // 把顺序颠倒回去
	// log.Printf("为%v对话检索生成上下文, 查询SQL为: %#v", req.ChatID, ormSQL)

	err = ormSQL.
		Scan(&res).Error

	// log.Printf("历史消息查询逻辑返回结果: %#v", res)

	return res, err
}

// 获取历史对话列表

func (msg *MessageService) GetChatList(req *ChatListReq) (res []SimpleChat, err error) {
	res = []SimpleChat{}

	err = msg.db.Model(&models.Message{}).
		Where("type = ?", chatMessageTypeAI).
		// 排除早期没有加入system prompt的对话历史; 排除system prompt
		// 只要AI的回应( 用户的消息大多太短 )

		// MIN 运算后会变成字符串
		Select("chat_id, MIN(created_at) as min_time, "+
			"substr(REPLACE(REPLACE(content, '\\n', ' '), '\\r', ' '), 1, ?) "+
			"as content", req.MaxTitleLength).
		// 替换换行符并截断内容
		Group("chat_id").
		Order("created_at desc").
		Offset((req.Page - 1) * req.Size).Limit(req.Size).
		Scan(&res).Error
	if err != nil {
		log.Printf("对话列表查询错误: %v", err)
		log.Printf("%v", string(debug.Stack()))
		return res, err
	}

	return res, err
}

func (msg *MessageService) DeleteChat(chatID string) error {
	// 启用事务
	return msg.db.Transaction(func(tx *gorm.DB) error {
		return tx.Where("chat_id = ?", chatID).Delete(&models.Message{}).Error
	})
}
