package v2

import (
	"backend/entity/models"
	"backend/pkg/tokenizer"
	"context"
	"log"
	"sync"

	"github.com/google/uuid"
	"github.com/tmc/langchaingo/llms"
	"gorm.io/gorm"
)

// ChatMessageTypeBackend 告诉AI这是运维dashboard后端给的响应
var ChatMessageTypeBackend llms.ChatMessageType = "backend"

/*
AI的回复也好, system prompt也罢, 都需要进行数据库持久化
*/

type ChatMessage struct {
	ChatID  string `form:"chat_id" json:"chat_id" binding:"omitempty" gorm:"column:chat_id;type:varchar(36)"`
	Content string `form:"message" json:"message" binding:"required" gorm:"column:content;type:text"`

	Type  llms.ChatMessageType `gorm:"column:type;serializer:json;comment:对话角色"`
	Token int                  `gorm:"column:token;comment:消息预计消耗的Token数(从Channel通道出来之后由worker进行计算)"`
}

func (msg *ChatMessage) PostInit() {
	msg.Type = llms.ChatMessageTypeHuman // 前端发过来的默认是用户发的消息
	// 不进行Token计算
	if msg.ChatID == "" {
		msg.ChatID = uuid.New().String()
	}
}

type LLMChatPersistor struct {
	db *gorm.DB

	wg sync.WaitGroup // 用于确保所有worker已关闭

	priChanSize int // 一级消息缓冲通道大小
	priChan     chan *ChatMessage
	secChanSize int // 二级消息缓冲通道大小
	secChan     chan *ChatMessage
	workerSize  int // worker数量(感觉应该用不上)

	moverCtx        context.Context
	moverCancel     func()
	persistorCtx    context.Context
	persistorCancel func()

	quit chan semaphore
}

func NewLLMChatPersistor(db *gorm.DB) *LLMChatPersistor {
	const priChanSize = 32
	const secChanSize = 128
	const workerSize = 4

	return &LLMChatPersistor{
		db:          db,
		priChanSize: priChanSize,
		secChanSize: secChanSize,
		workerSize:  workerSize,
	}
}

// SaveOneMessage Token计算完成之后才进行入库操作
func (p *LLMChatPersistor) SaveOneMessage(msg *ChatMessage) error {
	err := p.db.Model(&models.Message{}).
		Create(&models.Message{
			ChatID:  msg.ChatID,
			Content: msg.Content,
			Type:    string(msg.Type),
			Token:   tokenizer.GetTokenCount(msg.Content),
		}).Error
	return err
}

// open 打开通道
func (p *LLMChatPersistor) open() {
	p.priChan = make(chan *ChatMessage, p.priChanSize)
	p.secChan = make(chan *ChatMessage, p.secChanSize)

	p.moverCtx, p.moverCancel = context.WithCancel(context.Background())
	p.persistorCtx, p.persistorCancel = context.WithCancel(context.Background())
}

func (p *LLMChatPersistor) AtomicPush(msg *ChatMessage) error {
	if msg == nil {
		return ErrNilMessage
	}

	select {
	case p.priChan <- msg:
	default:
		// 如果一级缓冲已满, 则将消息放入二级缓冲
		select {
		case p.secChan <- msg:
		default:
			// 如果二级缓冲已满, 则丢弃消息
			return ErrMsgPersistorBufferFull
		}
	}
	return nil
}

// bufferMover 负责将消息从二级缓冲移入一级缓冲
func (p *LLMChatPersistor) bufferMover() {
	defer p.wg.Done()

	for {
		select {
		case msg, ok := <-p.secChan:
			if !ok {
				return
			}
			if msg != nil && p.priChan != nil {
				select {
				case p.priChan <- msg:
				default:
					// 如果一级缓冲已满, 则丢弃消息
				}
			}
		case <-p.moverCtx.Done():
			for msg := range p.priChan {
				if msg != nil {
					p.priChan <- msg
				}
			}
			return
		}
	}
}

func (p *LLMChatPersistor) persistor() {
	defer p.wg.Done()

	for {
		select {
		case msg, ok := <-p.priChan:
			if !ok {
				return
			}
			if msg != nil {
				err := p.SaveOneMessage(msg)
				if err != nil {
					// 处理保存错误
					log.Printf("LLM聊天消息保存失败: %v", err)
				}
			}
		case <-p.persistorCtx.Done():
			for msg := range p.priChan {
				if msg != nil {
					err := p.SaveOneMessage(msg)
					if err != nil {
						log.Printf("LLM聊天消息保存失败: %v", err)
					}
				}
			}

			return
		}
	}
}

// Start 启动通道, 并启动协程
func (p *LLMChatPersistor) Start() {
	p.open()

	p.wg.Add(2)
	go p.bufferMover()
	go p.persistor()
}

// Stop 停止异步消息持久化服务
func (p *LLMChatPersistor) Stop() {
	close(p.priChan)
	close(p.secChan)
	log.Printf("已关闭消息异步持久化通道")

	p.moverCancel()
	p.persistorCancel()
	p.wg.Wait()
}
