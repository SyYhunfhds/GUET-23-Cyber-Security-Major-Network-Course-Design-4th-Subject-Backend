package llm_test

import (
	"backend/DTO/response"
	sse_resp "backend/DTO/response/sse-resp"
	"backend/entity/models"
	hubV2 "backend/hubs/v2"
	"backend/pkg/tokenizer"
	svcV2 "backend/services/v2"
	"backend/services/v2/forLLM"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/flosch/pongo2/v6"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/spf13/viper"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

/*
部署安装
```sh
mkdir my-ai-backend
cd my-ai-backend
go mod init my-ai-backend

# 下载 LangChainGo 库
go get github.com/tmc/langchaingo@latest
```

由于项目要在国内使用，所以只能使用国内AI, 需要将openai客户端的API替换成国内AI
*/

type API struct {
	BaseURL   string `yaml:"base_url" mapstructure:"base_url"`
	APIKey    string `yaml:"api_key" mapstructure:"api_key"`
	ModelName string `yaml:"model" mapstructure:"model"`
}
type SiliconFlow struct {
}

type APIConfig struct {
	API
	SiliconFlow
}

var config APIConfig
var configLoadOnce sync.Once

// 第零步: 加载配置——由于测试代码也会被上传到Github, 所以API密钥等信息需要外置在配置文件中
func TestLoadConfig(t *testing.T) {
	configLoadOnce.Do(func() {
		viper.SetConfigName("config")
		viper.AddConfigPath(".")
		viper.SetConfigType("yaml")

		if err := viper.ReadInConfig(); err != nil {
			t.Errorf("配置读取失败: %s", err)
		}

		if err := viper.Unmarshal(&config); err != nil {
			t.Errorf("配置序列化失败: %s", err)
		}

		if config.API.BaseURL == "" {
			t.Error("API.BaseURL为空")
		}
		if config.API.APIKey == "" {
			t.Error("API.APIKey为空")
		}
		if config.API.ModelName == "" {
			t.Error("API.ModelName为空")
		}

		fmt.Printf("%#v\n", config)
	})
}

// 第一步: 测试基础对话

/*
	报错展示

# backend/tests/llm-test
C:\Users\SyYhunfhds\go\pkg\mod\github.com\tmc\langchaingo@v0.1.14\llms\count_tokens.go:6:2: missing go.sum entry for module providing package github.com/pkoukk/tiktoken-go (imported by github.com/tmc/langchaingo/llms); to add:
FAIL

	go get github.com/tmc/langchaingo/llms@v0.1.14

tiktoken-go 是 LangChainGo 用来计算 Token 数量的一个底层依赖库。当你引入 langchaingo 时，
Go 会下载它，但有时候它关联的二级依赖没有被自动写入你项目的 go.sum 文件中，导致校验失败
补一下依赖即可:
go get github.com/pkoukk/tiktoken-go
*/

// TestSimpleChat 测试基础对话
func _TestSimpleChat(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	llm, err := openai.New(
		openai.WithBaseURL(config.API.BaseURL),
		openai.WithToken(config.API.APIKey),
		openai.WithModel(config.API.ModelName),
	)
	if err != nil {
		t.Errorf("创建LLM实例失败: %s", err)
		return
	}

	completion, err := llm.GenerateContent(ctx,
		[]llms.MessageContent{
			// 指定对话角色, 这里是Human人类
			llms.TextParts(llms.ChatMessageTypeHuman, "你好, 请你介绍一下你自己。"),
		},
	)
	if err != nil {
		t.Errorf("生成内容失败: %s", err)
		return
	}

	fmt.Printf("%s\n", completion.Choices[0].Content)
}

// 测试流式推送对话
func _TestSSEChat(t *testing.T) {
	// t.Parallel()
	r := gin.Default()

	// 初始化对话
	llm, err := openai.New(
		openai.WithBaseURL(config.API.BaseURL),
		openai.WithToken(config.API.APIKey),
		openai.WithModel(config.API.ModelName),
	)
	if err != nil {
		t.Errorf("创建LLM实例失败: %s", err)
		return
	}

	// 定义聊天API
	r.POST("/chat", func(c *gin.Context) {
		var msg struct {
			Message string `json:"message" binding:"required"`
		}
		if err := c.ShouldBindJSON(&msg); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		sse_resp.SetSSEHeaders(c)

		_, err := llm.GenerateContent(
			c.Request.Context(),
			[]llms.MessageContent{llms.TextParts(llms.ChatMessageTypeHuman, msg.Message)},
			llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
				c.SSEvent("message", string(chunk))
				c.Writer.Flush()
				return nil
			}),
		)
		if err != nil {
			sse_resp.SSEError(c, err.Error())
			t.Errorf("对话推送失败: %s", err)
			return
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	ticker := time.NewTicker(time.Second)
	defer cancel()
	defer ticker.Stop()
	runHTTPOnce := make(chan bool, 1)
	runHTTPOnce <- true

	for {
		select {
		case <-ctx.Done():
			log.Printf("服务已停止")
			os.Exit(0)
		case <-runHTTPOnce:
			log.Printf("服务已启动, 请访问 http://127.0.0.1:7980/chat")
			_ = r.Run("127.0.0.1:7980")
		case <-ticker.C:
			log.Printf("当前时间为: %v", time.Now().Format("2006-01-02 15:04:05"))
		}
	}
}

// 第三步: 保存和管理对话历史
/*
LLM（大模型）本质上是无状态的。它之所以能记得你之前说过的话，是因为后端在每次调用时，
都把**“历史对话 + 当前问题”**打包成一个长列表一起发给了它。
*/

// 首先需要一个内存级的记忆库
type chatID = string                 // 用UUID代替就行了
type message = []llms.MessageContent // MessageContent是一个分段的消息列表, 因为LLM的响应就是一个长长的列表
type history struct {
	chats map[chatID]message
	mu    sync.RWMutex
}

var h = history{
	chats: make(map[chatID]message),
	mu:    sync.RWMutex{},
}

// 一些辅助DTO
type msgWithID struct {
	ID      chatID `json:"id" binding:"omitempty"`
	Message string `json:"message" binding:"required"`
}

/*
```ts
interface msg {
	id?: string
	message: string
}
```
*/

// TestSimpleChatHistory 测试保存和管理对话历史
func _TestSimpleChatHistory(t *testing.T) {
	// t.Parallel()
	r := gin.Default()
	// 允许浏览器的CORS请求
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"POST", "GET", "OPTIONS", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 初始化对话
	llm, err := openai.New(
		openai.WithBaseURL(config.API.BaseURL),
		openai.WithToken(config.API.APIKey),
		openai.WithModel(config.API.ModelName),
	)
	if err != nil {
		t.Errorf("创建LLM实例失败: %s", err)
		return
	}

	// 定义聊天API
	r.POST("/chat", func(c *gin.Context) {
		var req msgWithID
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		if req.ID == "" {
			req.ID = uuid.New().String()
		}

		// 获取并更新历史记录
		h.mu.Lock()
		history, exists := h.chats[req.ID]
		if !exists {
			h.chats[req.ID] = make(message, 1)
			// 设置System Prompt
			h.chats[req.ID][0] = llms.TextParts(llms.ChatMessageTypeSystem, "你是一个专业的助手。") // 把用户的对话加进去
		}
		userMsg := llms.TextParts(llms.ChatMessageTypeHuman, req.Message)
		h.chats[req.ID] = append(history, userMsg) // history是切片类型, 是引用传递的, 所以状态应该是同步的
		h.mu.Unlock()                              // 解开写锁

		sse_resp.SetSSEHeaders(c) // 设置请求体并刷新缓冲区

		var aiRespBuilder strings.Builder // 缓存AI响应
		_, err := llm.GenerateContent(
			c.Request.Context(),
			h.chats[req.ID],
			llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
				content := string(chunk)
				aiRespBuilder.WriteString(content)
				c.SSEvent("message", aiRespBuilder.String())
				c.Writer.Flush()
				return nil
			}),
		)
		if err != nil {
			sse_resp.SSEError(c, err.Error())
			t.Errorf("对话推送失败: %s", err)
			return
		}

		// 最后把AI的回答放入历史记录中
		h.mu.Lock()
		aiMsg := llms.TextParts(llms.ChatMessageTypeAI, aiRespBuilder.String())
		h.chats[req.ID] = append(h.chats[req.ID], aiMsg)
		/*
			AI对话历史可能会太长, 可能会消耗大量 Token（费钱）、模型处理变慢、甚至超过模型的最大上下文限制
			这时可以仅保留最近的消息
		*/
		saveMaxSize := 10
		if len(history) > saveMaxSize {
			history = history[len(history)-saveMaxSize:]
		}
		/*
			现在对话仍然是存在内存中的, 一断电就没了, 我们可以保存到数据库中(具体请看下一个单元测试)
		*/

		h.mu.Unlock()

		sse_resp.SSEDone(c, req.ID)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	ticker := time.NewTicker(time.Second)
	defer cancel()
	defer ticker.Stop()
	runHTTPOnce := make(chan bool, 1)
	runHTTPOnce <- true

	for {
		select {
		case <-ctx.Done():
			log.Printf("服务已停止")
			os.Exit(0)
		case <-runHTTPOnce:
			log.Printf("服务已启动, 请访问 http://127.0.0.1:7880/chat")
			_ = r.Run("127.0.0.1:7880") // 运行到这里就会被阻塞, 没办法被取消
		case <-ticker.C:
			log.Printf("当前时间为: %v", time.Now().Format("2006-01-02 15:04:05"))
		}
	}
}

// 第四步: 数据库持久化对话上下文

// 首先需要初始化一下数据库
var db, _ = gorm.Open(sqlite.Open("main.db"), &gorm.Config{
	Logger: logger.Default.LogMode(logger.Info),
})
var dbMigrateOnce = sync.Once{}

// 串行执行，确保这个能先执行
/*
 */
func TestMigrate(t *testing.T) {
	dbMigrateOnce.Do(func() {
		err := db.AutoMigrate(
			&models.Job{},
			&models.MetricLogV2{},
			&models.Agent{},
			&models.Message{},
		)
		if err != nil {
			panic("数据库模型自动迁移失败")
		}
		log.Printf("数据库迁移完成")
	})
}

var monitorCache = hubV2.NewMonitorManager(db)
var syncDispatcher = hubV2.NewAgentExecutor(monitorCache)

// 接下来需要一个Hub, 一个耦合同步API和异步持久化的Hub
type LabeledMessage struct {
	ChatID  string `json:"chat_id" gorm:"column:chat_id"` // UUID
	Role    string `json:"role" gorm:"column:role"`
	Content string `json:"content" gorm:"column:content"`
}

type messageHub struct {
	db *gorm.DB

	PersistChan chan *hubV2.ChatMessage // 由Gin服务所在的测试样例开启
	quit        chan struct{}           // 由类自己开启
}

/*
	报错展示

[0.000ms] [rows:-] SELECT * FROM `messages` WHERE chat_id = "c0843ca4-bfee-404f-88c9-196b44d19994" ORDER BY created_at asc LIMIT 10
panic: reflect: Field index out of range

扫描序列化的时候扫崩了好像
case msg := <-h.PersistChan:

	err := h.db.Model(&models.Message{}).
		Create(msg).Error
	if err != nil {
		log.Printf("持久化消息失败: %s", err)
	}

报错位置是在worker里
*/
func (h *messageHub) GetHistory(chatID string, limit int) []llms.MessageContent {
	rows, _ := h.db.Model(&models.Message{}).
		Where("chat_id = ?", chatID).
		Select("role, content"). // 这里要绑定下面的参数字段, 有几个就只能查几个
		Limit(limit).
		Order("created_at asc").
		Rows()
	defer func() {
		_ = rows.Close()
	}()

	if rows == nil {
		return []llms.MessageContent{}
	}

	var result []llms.MessageContent
	for rows.Next() {
		var role, content string
		err := rows.Scan(&role, &content)
		if err != nil {
			log.Printf("扫描序列化消息失败: %s", err)
			continue
		}

		// 转换角色
		var msgType llms.ChatMessageType
		switch role {
		case "human":
			msgType = llms.ChatMessageTypeHuman
		case "ai":
			msgType = llms.ChatMessageTypeAI
		case "system":
			msgType = llms.ChatMessageTypeSystem
		}
		result = append(result, llms.TextParts(msgType, content))
	}

	return result
}

// 给前端的消息DTO
type MessageDTO struct {
	Role      string    `gorm:"column:role" json:"role"`
	Content   string    `gorm:"column:content" json:"content"`
	CreatedAt time.Time `gorm:"created_at" json:"created_at"`
}

// 获取消息用于前端渲染历史对话
func (h *messageHub) GetHistoryForFront(chatID string, limit int) (messages []MessageDTO, err error) {
	messages = []MessageDTO{}

	err = h.db.Model(&models.Message{}).
		Where("chat_id = ? AND( role = \"ai\" OR role = \"human\")", chatID).
		Select("role, content, created_at").
		Limit(limit).
		Order("created_at desc").
		Scan(&messages).Error

	return messages, err
}

// GetHistoryWithBudget 一边计算Token一边获取历史对话
//
// 这次limit可以给大一点
func (h *messageHub) GetHistoryWithBudget(chatID string, limit int, budget int) []llms.MessageContent {
	rows, _ := h.db.Model(&models.Message{}).
		Where("chat_id = ?", chatID).
		Select("role, content"). // 这里要绑定下面的参数字段, 有几个就只能查几个
		Limit(limit).
		Order("created_at desc").
		Rows()
	defer func() {
		_ = rows.Close()
	}()

	if rows == nil {
		return []llms.MessageContent{}
	}

	var allMessages []llms.MessageContent
	for rows.Next() {
		var role, content string
		err := rows.Scan(&role, &content)
		if err != nil {
			log.Printf("扫描序列化消息失败: %s", err)
			continue
		}

		// 转换角色
		var msgType llms.ChatMessageType
		switch role {
		case "human":
			msgType = llms.ChatMessageTypeHuman
		case "ai":
			msgType = llms.ChatMessageTypeAI
		case "system":
			msgType = llms.ChatMessageTypeSystem
		}
		allMessages = append(allMessages, llms.TextParts(msgType, content))
	}

	var finalMessages []llms.MessageContent
	currentTokens := 0

	// 累加计算token, 老的就不要了
	for _, messageContent := range allMessages {
		msgToken := tokenizer.GetMessageTokenCount([]llms.MessageContent{messageContent})

		if currentTokens+msgToken > budget {
			log.Printf("当前对话历史共%v条对话, Token预计为%v, 触发截断", len(finalMessages), currentTokens)
			break // 新的Token预算超过了就不要了
		}

		// 消息是按创建时间降序排序的, 所以添加消息的时候如果还按原本的顺序的话就是新到旧, 而AI需要的是旧到新
		finalMessages = append([]llms.MessageContent{messageContent}, finalMessages...)
		currentTokens += msgToken
	}
	log.Printf("当前对话历史共%v条对话, Token预计为%v", len(finalMessages), currentTokens)

	return finalMessages
}

// 修改逻辑, 改为直接查询Type
func (h *messageHub) GetHistoryWithBudgetV2(chatID string, limit int, budget int) []llms.MessageContent {
	rows, _ := h.db.Model(&models.Message{}).
		Where("chat_id = ?", chatID).
		Select("type, content"). // 这里要绑定下面的参数字段, 有几个就只能查几个
		Limit(limit).
		Order("created_at desc").
		Rows()
	defer func() {
		_ = rows.Close()
	}()

	if rows == nil {
		return []llms.MessageContent{}
	}

	var allMessages []llms.MessageContent
	for rows.Next() {
		var role llms.ChatMessageType
		var content string
		err := rows.Scan(&role, &content)
		if err != nil {
			log.Printf("扫描序列化消息失败: %s", err)
			continue
		}

		allMessages = append(allMessages, llms.TextParts(role, content))
	}

	var finalMessages []llms.MessageContent
	currentTokens := 0

	// 累加计算token, 老的就不要了
	for _, messageContent := range allMessages {
		msgToken := tokenizer.GetMessageTokenCount([]llms.MessageContent{messageContent})

		if currentTokens+msgToken > budget {
			log.Printf("当前对话历史共%v条对话, Token预计为%v, 触发截断", len(finalMessages), currentTokens)
			break // 新的Token预算超过了就不要了
		}

		// 消息是按创建时间降序排序的, 所以添加消息的时候如果还按原本的顺序的话就是新到旧, 而AI需要的是旧到新
		finalMessages = append([]llms.MessageContent{messageContent}, finalMessages...)
		currentTokens += msgToken
	}
	log.Printf("当前对话历史共%v条对话, Token预计为%v", len(finalMessages), currentTokens)

	return finalMessages
}

func (h *messageHub) Persistor() {
	if h.PersistChan == nil {
		panic("通道未开启")
	}
	for {
		select {
		case msg := <-h.PersistChan:
			err := h.db.Model(&models.Message{}).
				Create(&models.Message{
					ChatID:  msg.ChatID,
					Type:    string(msg.Type),
					Content: msg.Content,
				}).Error
			if err != nil {
				log.Printf("持久化消息失败: %s", err)
			}
		case <-h.quit:
			for msg := range h.PersistChan {
				err := h.db.Model(&models.Message{}).
					Create(&models.Message{
						ChatID:  msg.ChatID,
						Type:    string(msg.Type),
						Content: msg.Content,
					}).Error
				if err != nil {
					log.Printf("持久化消息失败: %s", err)
				}
			}
			return
		}
	}

}
func (h *messageHub) Quit() {
	h.quit <- struct{}{}
}

func _TestHistoryPersistence(t *testing.T) {
	var hub = messageHub{
		db:          db,
		PersistChan: make(chan *hubV2.ChatMessage, 16),
		quit:        make(chan struct{}),
	}
	go hub.Persistor()
	defer hub.Quit()
	defer close(hub.PersistChan)

	r := gin.Default()
	// 允许浏览器的CORS请求
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"POST", "GET", "OPTIONS", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 初始化对话
	llm, err := openai.New(
		openai.WithBaseURL(config.API.BaseURL),
		openai.WithToken(config.API.APIKey),
		openai.WithModel(config.API.ModelName),
	)
	if err != nil {
		t.Errorf("创建LLM实例失败: %s", err)
		return
	}

	// 定义聊天API
	r.POST("/chat", func(c *gin.Context) {
		var req msgWithID
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		var isFirstChat bool // 如果用户是第一次聊天, 则返回UUID
		if req.ID == "" {
			req.ID = uuid.New().String()
			isFirstChat = true
		}

		// 获取并更新历史记录
		history := hub.GetHistoryWithBudget(req.ID, 50, 4096)
		// 将当前用户的对话加入到上下文
		usrMsg := llms.TextParts(llms.ChatMessageTypeHuman, req.Message)
		history = append(
			history,
			usrMsg)

		sse_resp.SetSSEHeaders(c) // 设置请求体并刷新缓冲区
		if isFirstChat {
			sse_resp.SSEInit(c, req.ID)
		}

		var aiRespBuilder strings.Builder // 缓存AI响应
		_, err := llm.GenerateContent(
			c.Request.Context(),
			history, // 注意是[]llms.MessageContent类型, 所以是要把整个history塞进去
			llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
				content := string(chunk)
				aiRespBuilder.WriteString(content)
				c.SSEvent("message", content)
				c.Writer.Flush()
				return nil
			}),
		)
		if err != nil {
			sse_resp.SSEError(c, err.Error())
			t.Errorf("对话推送失败: %s", err)

			for idx, msg := range history {
				fmt.Printf("[%v] %#v\n", idx+1, msg)
			}

			return
		}

		// 异步存储用户消息 // 一定要成功收到回复后再保存用户对话
		hub.PersistChan <- &hubV2.ChatMessage{
			ChatID:  req.ID,
			Type:    llms.ChatMessageTypeHuman,
			Content: req.Message,
		}

		// 最后把AI的回答放入数据库中
		hub.PersistChan <- &hubV2.ChatMessage{
			ChatID:  req.ID,
			Type:    llms.ChatMessageTypeAI,
			Content: aiRespBuilder.String(),
		}

		sse_resp.SSEDone(c, "对话推送已结束")
	})

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	ticker := time.NewTicker(5 * time.Second)
	defer cancel()
	defer ticker.Stop()
	runHTTPOnce := make(chan bool, 1)
	runHTTPOnce <- true

	// 准备Http Server以便协程启动和关闭服务
	srv := &http.Server{
		Addr:    "127.0.0.1:7780",
		Handler: r,
	}

	for {
		select {
		case <-ctx.Done():
			log.Printf("预定的休眠时间已到达, 延迟5秒关闭服务")
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer shutdownCancel()

			if err := srv.Shutdown(shutdownCtx); err != nil {
				log.Fatalf("服务关闭失败: %s", err)
			}
			log.Printf("服务已关闭")
			return

		case <-runHTTPOnce:
			go func() {
				if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Fatalf("启动服务失败: %s", err)
				}
			}()
			log.Printf("服务已启动, 请访问 http://127.0.0.1:7780/chat")
		case <-ticker.C:
			// log.Printf("当前时间为: %v", time.Now().Format("2006-01-02 15:04:05"))
		}
	}
}

// Ctrl C优雅结束服务版
// 第五步: 使用tiktoken-go计算token消耗
func _TestShutdownHTTPGracefully(t *testing.T) {
	var hub = messageHub{
		db:          db,
		PersistChan: make(chan *hubV2.ChatMessage, 16),
		quit:        make(chan struct{}, 1),
	}
	go hub.Persistor()
	defer hub.Quit()
	defer close(hub.PersistChan)

	r := gin.Default()
	// 允许浏览器的CORS请求
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"POST", "GET", "OPTIONS", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 初始化对话
	llm, err := openai.New(
		openai.WithBaseURL(config.API.BaseURL),
		openai.WithToken(config.API.APIKey),
		openai.WithModel(config.API.ModelName),
	)
	if err != nil {
		t.Errorf("创建LLM实例失败: %s", err)
		return
	}

	// 定义聊天API
	r.POST("/chat", func(c *gin.Context) {
		var req msgWithID
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		var isFirstChat bool // 如果用户是第一次聊天, 则返回UUID
		if req.ID == "" {
			req.ID = uuid.New().String()
			isFirstChat = true
		}

		// 获取并更新历史记录
		history := hub.GetHistoryWithBudget(req.ID, 50, 4096)
		// 将当前用户的对话加入到上下文
		usrMsg := llms.TextParts(llms.ChatMessageTypeHuman, req.Message)
		history = append(
			history,
			usrMsg)

		sse_resp.SetSSEHeaders(c) // 设置请求体并刷新缓冲区
		if isFirstChat {
			sse_resp.SSEInit(c, req.ID)
		}

		var aiRespBuilder strings.Builder // 缓存AI响应
		_, err := llm.GenerateContent(
			c.Request.Context(),
			history, // 注意是[]llms.MessageContent类型, 所以是要把整个history塞进去
			llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
				content := string(chunk)
				aiRespBuilder.WriteString(content)
				c.SSEvent("message", content)
				c.Writer.Flush()
				return nil
			}),
		)
		if err != nil {
			sse_resp.SSEError(c, err.Error())
			t.Errorf("对话推送失败: %s", err)

			for idx, msg := range history {
				fmt.Printf("[%v] %#v\n", idx+1, msg)
			}

			return
		}

		// 异步存储用户消息 // 一定要成功收到回复后再保存用户对话
		hub.PersistChan <- &hubV2.ChatMessage{
			ChatID:  req.ID,
			Type:    llms.ChatMessageTypeHuman,
			Content: req.Message,
		}

		// 最后把AI的回答放入数据库中
		hub.PersistChan <- &hubV2.ChatMessage{
			ChatID:  req.ID,
			Type:    llms.ChatMessageTypeAI,
			Content: aiRespBuilder.String(),
		}

		sse_resp.SSEDone(c, "对话推送已结束")
	})

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	ticker := time.NewTicker(5 * time.Second)
	defer cancel()
	defer ticker.Stop()
	runHTTPOnce := make(chan bool, 1)
	runHTTPOnce <- true

	// 准备Http Server以便协程启动和关闭服务
	srv := &http.Server{
		Addr:    "127.0.0.1:7780",
		Handler: r,
	}

	// 准备监听系统信号量, 拦截Ctrl C并优雅地关闭服务
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM) // 监听Ctrl C信号和生产环境常用的一个信号
	// Interrupt 用户按 Ctrl+C 时触发
	// SIGTERM 系统发送终止请求时触发

	for {
		select {
		case <-ctx.Done():
			log.Printf("预定的休眠时间已到达, 延迟5秒关闭服务")
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer shutdownCancel()

			if err := srv.Shutdown(shutdownCtx); err != nil {
				log.Fatalf("服务关闭失败: %s", err)
			}
			log.Printf("服务已关闭")
			return
		case <-quit: // 等待信号
			log.Printf("监听到程序退出信号")
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 1*time.Second)
			defer shutdownCancel()
			if err := srv.Shutdown(shutdownCtx); err != nil {
				log.Fatalf("服务关闭失败: %s", err)
			}
			log.Printf("HTTP服务已关闭")
			goto End

		case <-runHTTPOnce:
			go func() {
				if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Fatalf("启动服务失败: %s", err)
				}
			}()
			log.Printf("服务已启动, 请访问 http://127.0.0.1:7780/chat")
		case <-ticker.C:
			// log.Printf("当前时间为: %v", time.Now().Format("2006-01-02 15:04:05"))
		}
	}
End:
	log.Printf("等待一秒关闭其他服务")
	hub.Quit()
	time.Sleep(1 * time.Second)
	return
}

// 第六步: 模板提示词 (以创建动作为例)
const taskCreateTplFilepath = "tpl-task-create-v3.md"

var taskCreateTpl = pongo2.Must(pongo2.FromFile(taskCreateTplFilepath))

var agentMgrService = forLLM.NewAgentMgrService(db)

type TaskController struct {
	log *zap.SugaredLogger

	taskHub    *hubV2.JobHub
	taskPusher *hubV2.TaskResultPusherHub
	taskSvc    *svcV2.JobService
}

var tc = &TaskController{
	log:        zap.S(),
	taskHub:    hubV2.DefaultJobHub(), // 我们只需要获取到动作就行
	taskPusher: nil,
	taskSvc:    nil,
}

/*
renderTaskCreateString 渲染用于创建查询任务的提示词

这里的副作用就是会初始化一个不能存储数据的JobHubExecutor
*/
func renderTaskCreateString(isNewChat bool) (prompt string, token int) {
	agents, err := agentMgrService.GetAgentList()
	if err != nil {
		log.Fatalf("资产列表获取失败: %v", err.Error())
	}

	jsonBytes, err := json.Marshal(agents)
	if err != nil {
		log.Fatalf("资产列表JSON序列化失败: %v", err.Error())
	}

	// 这里的副作用就是会初始化一个不能存储数据的JobHubExecutor
	tc.taskHub.Executor = hubV2.NewJobHubExecutor(nil)
	fixedActions := tc.taskHub.Executor.AvailFixedCodes
	fmt.Printf("固定动作为: %+v\n", fixedActions)

	renderedTpl, err := taskCreateTpl.Execute(pongo2.Context{
		"agents":        string(jsonBytes),
		"fixed_actions": fixedActions,
	})
	return renderedTpl, tokenizer.GetTokenCount(renderedTpl)
}

func _TestPromptTemplateV1(t *testing.T) {
	var hub = messageHub{
		db:          db,
		PersistChan: make(chan *hubV2.ChatMessage, 16),
		quit:        make(chan struct{}, 1),
	}
	go hub.Persistor()
	defer hub.Quit()
	defer close(hub.PersistChan)

	r := gin.Default()
	// 允许浏览器的CORS请求
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"POST", "GET", "OPTIONS", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 初始化对话
	llm, err := openai.New(
		openai.WithBaseURL(config.API.BaseURL),
		openai.WithToken(config.API.APIKey),
		openai.WithModel(config.API.ModelName),
	)
	if err != nil {
		t.Errorf("创建LLM实例失败: %s", err)
		return
	}

	// 定义聊天API
	r.POST("/chat", func(c *gin.Context) {
		var req msgWithID
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		var isFirstChat bool // 如果用户是第一次聊天, 则返回UUID
		if req.ID == "" {
			req.ID = uuid.New().String()
			isFirstChat = true
		}

		// 先获取系统对话上下文
		systemToken := 0
		var systemPrompt string
		if isFirstChat {
			systemPrompt, systemToken = renderTaskCreateString(isFirstChat)
			log.Printf("系统提示词Token预计消耗为%v", systemToken)
			// 然后在这个预算下获取上下文 (4096不太够用了)
		}
		history := hub.GetHistoryWithBudget(req.ID, 50, 8192-systemToken)
		if isFirstChat { // 仅当是第一次聊天才把系统提示词放进去
			history = append(
				history,
				llms.TextParts(llms.ChatMessageTypeSystem, systemPrompt))
		}

		history = append(
			history,
			llms.TextParts(llms.ChatMessageTypeSystem, systemPrompt))

		// 将当前用户的对话加入到上下文
		usrMsg := llms.TextParts(llms.ChatMessageTypeHuman, req.Message)
		history = append(
			history,
			usrMsg)

		sse_resp.SetSSEHeaders(c) // 设置请求体并刷新缓冲区
		if isFirstChat {
			sse_resp.SSEInit(c, req.ID)
		}

		var aiRespBuilder strings.Builder // 缓存AI响应
		_, err := llm.GenerateContent(
			c.Request.Context(),
			history, // 注意是[]llms.MessageContent类型, 所以是要把整个history塞进去
			llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
				content := string(chunk)
				aiRespBuilder.WriteString(content)
				c.SSEvent("message", gin.H{
					"content": content,
				})
				c.Writer.Flush()
				return nil
			}),
		)
		if err != nil {
			sse_resp.SSEError(c, err.Error())
			t.Errorf("对话推送失败: %s", err)

			for idx, msg := range history {
				fmt.Printf("[%v] %#v\n", idx+1, msg)
			}

			return
		}

		if isFirstChat {
			// 异步存储系统提示词
			hub.PersistChan <- &hubV2.ChatMessage{
				ChatID:  req.ID,
				Type:    llms.ChatMessageTypeSystem,
				Content: systemPrompt,
			}
		}

		// 异步存储用户消息 // 一定要成功收到回复后再保存用户对话
		hub.PersistChan <- &hubV2.ChatMessage{
			ChatID:  req.ID,
			Type:    llms.ChatMessageTypeHuman,
			Content: req.Message,
		}

		// 最后把AI的回答放入数据库中
		hub.PersistChan <- &hubV2.ChatMessage{
			ChatID:  req.ID,
			Type:    llms.ChatMessageTypeAI,
			Content: aiRespBuilder.String(),
		}

		sse_resp.SSEDone(c, "对话推送已结束")
	})

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	ticker := time.NewTicker(5 * time.Second)
	defer cancel()
	defer ticker.Stop()
	runHTTPOnce := make(chan bool, 1)
	runHTTPOnce <- true

	// 准备Http Server以便协程启动和关闭服务
	addr := "0.0.0.0:7980"
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// 准备监听系统信号量, 拦截Ctrl C并优雅地关闭服务
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM) // 监听Ctrl C信号和生产环境常用的一个信号
	// Interrupt 用户按 Ctrl+C 时触发
	// SIGTERM 系统发送终止请求时触发

	for {
		select {
		case <-ctx.Done():
			log.Printf("预定的休眠时间已到达, 延迟5秒关闭服务")
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer shutdownCancel()

			if err := srv.Shutdown(shutdownCtx); err != nil {
				log.Fatalf("服务关闭失败: %s", err)
			}
			log.Printf("服务已关闭")
			return
		case <-quit: // 等待信号
			log.Printf("监听到程序退出信号")
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 1*time.Second)
			defer shutdownCancel()
			if err := srv.Shutdown(shutdownCtx); err != nil {
				log.Fatalf("服务关闭失败: %s", err)
			}
			log.Printf("HTTP服务已关闭")
			goto End

		case <-runHTTPOnce:
			go func() {
				if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Fatalf("启动服务失败: %s", err)
				}
			}()
			log.Printf("服务已启动, 请访问 %v/chat", addr)
		case <-ticker.C:
			// log.Printf("当前时间为: %v", time.Now().Format("2006-01-02 15:04:05"))
		}
	}
End:
	log.Printf("等待一秒关闭其他服务")
	hub.Quit()
	time.Sleep(1 * time.Second)
	return
}

func _TestHistoryMessage(t *testing.T) {
	var hub = messageHub{
		db:          db,
		PersistChan: make(chan *hubV2.ChatMessage, 16),
		quit:        make(chan struct{}, 1),
	}
	go hub.Persistor()
	defer hub.Quit()
	defer close(hub.PersistChan)

	r := gin.Default()
	// 允许浏览器的CORS请求
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"POST", "GET", "OPTIONS", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 初始化对话
	llm, err := openai.New(
		openai.WithBaseURL(config.API.BaseURL),
		openai.WithToken(config.API.APIKey),
		openai.WithModel(config.API.ModelName),
	)
	if err != nil {
		t.Errorf("创建LLM实例失败: %s", err)
		return
	}

	// 定义聊天API
	r.POST("/chat", func(c *gin.Context) {
		var req msgWithID
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		var isFirstChat bool // 如果用户是第一次聊天, 则返回UUID
		if req.ID == "" {
			req.ID = uuid.New().String()
			isFirstChat = true
		}

		// 先获取系统对话上下文
		systemToken := 0
		var systemPrompt string
		if isFirstChat {
			systemPrompt, systemToken = renderTaskCreateString(isFirstChat)
			log.Printf("系统提示词Token预计消耗为%v", systemToken)
			// 然后在这个预算下获取上下文 (4096不太够用了)
		}
		history := hub.GetHistoryWithBudget(req.ID, 50, 8192-systemToken)
		if isFirstChat { // 仅当是第一次聊天才把系统提示词放进去
			history = append(
				history,
				llms.TextParts(llms.ChatMessageTypeSystem, systemPrompt))
		}

		history = append(
			history,
			llms.TextParts(llms.ChatMessageTypeSystem, systemPrompt))

		// 将当前用户的对话加入到上下文
		usrMsg := llms.TextParts(llms.ChatMessageTypeHuman, req.Message)
		history = append(
			history,
			usrMsg)

		sse_resp.SetSSEHeaders(c) // 设置请求体并刷新缓冲区
		if isFirstChat {
			sse_resp.SSEInit(c, req.ID)
		}

		var aiRespBuilder strings.Builder // 缓存AI响应
		_, err := llm.GenerateContent(
			c.Request.Context(),
			history, // 注意是[]llms.MessageContent类型, 所以是要把整个history塞进去
			llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
				content := string(chunk)
				aiRespBuilder.WriteString(content)
				c.SSEvent("message", gin.H{
					"content": content,
				})
				c.Writer.Flush()
				return nil
			}),
		)
		if err != nil {
			sse_resp.SSEError(c, err.Error())
			t.Errorf("对话推送失败: %s", err)

			for idx, msg := range history {
				fmt.Printf("[%v] %#v\n", idx+1, msg)
			}

			return
		}

		if isFirstChat {
			// 异步存储系统提示词
			hub.PersistChan <- &hubV2.ChatMessage{
				ChatID:  req.ID,
				Type:    llms.ChatMessageTypeSystem,
				Content: systemPrompt,
			}
		}

		// 异步存储用户消息 // 一定要成功收到回复后再保存用户对话
		hub.PersistChan <- &hubV2.ChatMessage{
			ChatID:  req.ID,
			Type:    llms.ChatMessageTypeHuman,
			Content: req.Message,
		}

		// 最后把AI的回答放入数据库中
		hub.PersistChan <- &hubV2.ChatMessage{
			ChatID:  req.ID,
			Type:    llms.ChatMessageTypeAI,
			Content: aiRespBuilder.String(),
		}

		sse_resp.SSEDone(c, "对话推送已结束")
	})

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	ticker := time.NewTicker(5 * time.Second)
	defer cancel()
	defer ticker.Stop()
	runHTTPOnce := make(chan bool, 1)
	runHTTPOnce <- true

	// 准备Http Server以便协程启动和关闭服务
	addr := "0.0.0.0:7980"
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// 准备监听系统信号量, 拦截Ctrl C并优雅地关闭服务
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM) // 监听Ctrl C信号和生产环境常用的一个信号
	// Interrupt 用户按 Ctrl+C 时触发
	// SIGTERM 系统发送终止请求时触发

	for {
		select {
		case <-ctx.Done():
			log.Printf("预定的休眠时间已到达, 延迟5秒关闭服务")
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer shutdownCancel()

			if err := srv.Shutdown(shutdownCtx); err != nil {
				log.Fatalf("服务关闭失败: %s", err)
			}
			log.Printf("服务已关闭")
			goto End
		case <-quit: // 等待信号
			log.Printf("监听到程序退出信号")
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 1*time.Second)
			defer shutdownCancel()
			if err := srv.Shutdown(shutdownCtx); err != nil {
				log.Fatalf("服务关闭失败: %s", err)
			}
			log.Printf("HTTP服务已关闭")
			goto End

		case <-runHTTPOnce:
			go func() {
				if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Fatalf("启动服务失败: %s", err)
				}
			}()
			log.Printf("服务已启动, 请访问 %v/chat", addr)
		case <-ticker.C:
			// log.Printf("当前时间为: %v", time.Now().Format("2006-01-02 15:04:05"))
		}
	}
End:
	log.Printf("等待一秒关闭其他服务")
	hub.Quit()
	time.Sleep(1 * time.Second)
	return
}

// 第七步: 增加get_current_time Agent Tool Function

// 首先需要一个示例函数
func getCurrentTime() string {
	return time.Now().Format("2006-01-02 15:04:05")
}
func generateToolsDemo() []llms.Tool {
	tools := []llms.Tool{
		{
			Type: "function", //
			// 除了function还有code_interpreter和file_search
			/*
				但前者是openai专属, 后者是原retrieval/检索
			*/
			Function: &llms.FunctionDefinition{
				Name:        "get_current_time",
				Description: "获取系统当前准确时间",
				Parameters: map[string]any{
					"type": "object", // 除了object外还有什么参数类型呢？
					/*
						根节点固定为object, 因为其下就是JSON的嵌套对象了
					*/
					"properties": map[string]any{
						// 函数没有参数, 所以是空的
						// properties中定义具体的参数

						/*
							可以使用以下类型：
							    "string"：最常用。用于传递文本、日期等。
							        还可以配合 enum 使用："enum": ["low", "high"] 限制 AI 只能从这几个词里选。
							    "integer" / "number"：
							        integer 对应整数，number 对应浮点数。
							    "boolean"：布尔值。用于开关类参数。
							    "array"：数组/列表。
							        需要额外定义 items 字段来指定数组里元素的类型（比如 string 组成的数组）。
							    "object"：嵌套对象。
							        如果参数极其复杂，你可以在参数内部再套一层对象。
						*/
					},
				},
			},
		},
	}
	return tools
}

func _TestAgentToolDemo(t *testing.T) {
	var hub = messageHub{
		db:          db,
		PersistChan: make(chan *hubV2.ChatMessage, 16),
		quit:        make(chan struct{}, 1),
	}
	go hub.Persistor()
	defer hub.Quit()
	defer close(hub.PersistChan)

	r := gin.Default()
	// 允许浏览器的CORS请求
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"POST", "GET", "OPTIONS", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 初始化对话
	llm, err := openai.New(
		openai.WithBaseURL(config.API.BaseURL),
		openai.WithToken(config.API.APIKey),
		openai.WithModel(config.API.ModelName),
	)
	if err != nil {
		t.Errorf("创建LLM实例失败: %s", err)
		return
	}

	// 定义聊天API
	r.POST("/chat", func(c *gin.Context) {
		var req msgWithID
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		var isFirstChat bool // 如果用户是第一次聊天, 则返回UUID
		if req.ID == "" {
			req.ID = uuid.New().String()
			isFirstChat = true
		}

		if isFirstChat {
			/*
				systemPrompt, systemToken = renderTaskCreateString(isFirstChat)
					log.Printf("系统提示词Token预计消耗为%v", systemToken)
					// 然后在这个预算下获取上下文 (4096不太够用了)
			*/
		}
		history := hub.GetHistoryWithBudget(req.ID, 50, 8192)

		if isFirstChat { // 仅当是第一次聊天才把LLM工具提示词放进去

		}

		// 将当前用户的对话加入到上下文
		usrMsg := llms.TextParts(llms.ChatMessageTypeHuman, req.Message)
		history = append(
			history,
			usrMsg)

		// 然后告诉AI有哪些工具可以使用
		resp, err := llm.GenerateContent(context.Background(), history, llms.WithTools(generateToolsDemo()))
		if err != nil {
			response.ServiceErrorResp(err.Error(), c)
			return
		}
		choice := resp.Choices[0]

		sse_resp.SetSSEHeaders(c) // 设置请求体并刷新缓冲区
		if isFirstChat {
			sse_resp.SSEInit(c, req.ID)
		}

		// 设置请求头和AI响应字符串变量
		var aiRespBuilder strings.Builder // 缓存AI响应

		// 判断AI是否发出了工具调用申请
		if len(choice.ToolCalls) > 0 {
			log.Printf("AI申请调用工具")

			for _, tc := range choice.ToolCalls {
				switch tc.FunctionCall.Name {
				case "get_current_time":
					log.Printf("AI申请调用工具: get_current_time")

					timeResult := getCurrentTime()
					// 先把包含ToolID（结果ID）的结果加入到history中
					history = append(history, llms.TextParts(llms.ChatMessageTypeAI, choice.Content))

					// 然后放入工具执行的结果
					history = append(history, llms.MessageContent{
						Role: llms.ChatMessageTypeTool,
						Parts: []llms.ContentPart{
							llms.ToolCallResponse{
								ToolCallID: tc.ID, // 必须匹配ID
								Name:       tc.FunctionCall.Name,
								Content:    timeResult,
							},
						},
					})

					// 然后把执行结果推送到前端
					_, err := llm.GenerateContent(c.Request.Context(), history,
						llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
							content := string(chunk)
							aiRespBuilder.WriteString(content)
							c.SSEvent("message", gin.H{
								"content": content,
							})
							c.Writer.Flush()
							return nil
						}),
					)
					if err != nil {
						log.Printf("LLM返回结果错误: %s", err)
						sse_resp.SSEError(c, err.Error())
						return
					}

				}
			}
		} else {
			log.Printf("LLM正常回复")

			_, err := llm.GenerateContent(
				c.Request.Context(),
				history, // 注意是[]llms.MessageContent类型, 所以是要把整个history塞进去
				llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
					content := string(chunk)
					aiRespBuilder.WriteString(content)
					c.SSEvent("message", gin.H{
						"content": content,
					})
					c.Writer.Flush()
					return nil
				}),
			)
			if err != nil {
				sse_resp.SSEError(c, err.Error())
				t.Errorf("对话推送失败: %s", err)

				for idx, msg := range history {
					fmt.Printf("[%v] %#v\n", idx+1, msg)
				}

				return
			}
		}

		// 异步存储用户消息 // 一定要成功收到回复后再保存用户对话
		hub.PersistChan <- &hubV2.ChatMessage{
			ChatID:  req.ID,
			Type:    llms.ChatMessageTypeHuman,
			Content: req.Message,
		}

		// 最后把AI的回答放入数据库中
		hub.PersistChan <- &hubV2.ChatMessage{
			ChatID:  req.ID,
			Type:    llms.ChatMessageTypeAI,
			Content: aiRespBuilder.String(),
		}

		sse_resp.SSEDone(c, "对话推送已结束")
	})

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	ticker := time.NewTicker(5 * time.Second)
	defer cancel()
	defer ticker.Stop()
	runHTTPOnce := make(chan bool, 1)
	runHTTPOnce <- true

	// 准备Http Server以便协程启动和关闭服务
	addr := "0.0.0.0:7980"
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// 准备监听系统信号量, 拦截Ctrl C并优雅地关闭服务
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM) // 监听Ctrl C信号和生产环境常用的一个信号
	// Interrupt 用户按 Ctrl+C 时触发
	// SIGTERM 系统发送终止请求时触发

	for {
		select {
		case <-ctx.Done():
			log.Printf("预定的休眠时间已到达, 延迟5秒关闭服务")
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer shutdownCancel()

			if err := srv.Shutdown(shutdownCtx); err != nil {
				log.Fatalf("服务关闭失败: %s", err)
			}
			log.Printf("服务已关闭")
			goto End
		case <-quit: // 等待信号
			log.Printf("监听到程序退出信号")
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 1*time.Second)
			defer shutdownCancel()
			if err := srv.Shutdown(shutdownCtx); err != nil {
				log.Fatalf("服务关闭失败: %s", err)
			}
			log.Printf("HTTP服务已关闭")
			goto End

		case <-runHTTPOnce:
			go func() {
				if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Fatalf("启动服务失败: %s", err)
				}
			}()
			log.Printf("服务已启动, 请访问 %v/chat", addr)
		case <-ticker.C:
			// log.Printf("当前时间为: %v", time.Now().Format("2006-01-02 15:04:05"))
		}
	}
End:
	log.Printf("等待一秒关闭其他服务")
	hub.Quit()
	time.Sleep(1 * time.Second)
	return
}

// 第八步: 引入新的System Prompt和Agent Tools
func _TestIntegratedAgentTools(t *testing.T) {
	var hub = messageHub{
		db:          db,
		PersistChan: make(chan *hubV2.ChatMessage, 16),
		quit:        make(chan struct{}, 1),
	}
	go hub.Persistor()
	defer hub.Quit()
	defer close(hub.PersistChan)

	r := gin.Default()
	// 允许浏览器的CORS请求
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"POST", "GET", "OPTIONS", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 初始化对话
	llm, err := openai.New(
		openai.WithBaseURL(config.API.BaseURL),
		openai.WithToken(config.API.APIKey),
		openai.WithModel(config.API.ModelName),
	)
	if err != nil {
		t.Errorf("创建LLM实例失败: %s", err)
		return
	}

	// 定义聊天API
	r.POST("/chat", func(c *gin.Context) {
		var req msgWithID
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		var isFirstChat bool // 如果用户是第一次聊天, 则返回UUID
		if req.ID == "" {
			req.ID = uuid.New().String()
			isFirstChat = true
		}

		var history []llms.MessageContent
		var systemPrompt string
		if isFirstChat {
			/*
				systemPrompt, systemToken = renderTaskCreateString(isFirstChat)
					log.Printf("系统提示词Token预计消耗为%v", systemToken)
					// 然后在这个预算下获取上下文 (4096不太够用了)
			*/
			systemToken := 0
			systemPrompt, systemToken = renderTaskCreateString(isFirstChat)
			log.Printf("系统提示词Token预计消耗为%v", systemToken)

			history = hub.GetHistoryWithBudget(req.ID, 50, 8192-systemToken)
		}
		history = hub.GetHistoryWithBudget(req.ID, 50, 8192)

		if isFirstChat { // 仅当是第一次聊天才把LLM系统提示词放进去
			history = append(
				history,
				llms.TextParts(llms.ChatMessageTypeSystem, systemPrompt))
		}

		// 将当前用户的对话加入到上下文
		usrMsg := llms.TextParts(llms.ChatMessageTypeHuman, req.Message)
		history = append(
			history,
			usrMsg)

		// 然后告诉AI有哪些工具可以使用
		resp, err := llm.GenerateContent(context.Background(), history, llms.WithTools(
			syncDispatcher.ExportStaticTools(),
		))
		if err != nil {
			response.ServiceErrorResp(err.Error(), c)
			return
		}
		choice := resp.Choices[0]

		sse_resp.SetSSEHeaders(c) // 设置请求体并刷新缓冲区
		if isFirstChat {
			sse_resp.SSEInit(c, req.ID)
		}

		// 设置请求头和AI响应字符串变量
		var aiRespBuilder strings.Builder // 缓存AI响应

		// 判断AI是否发出了工具调用申请
		if len(choice.ToolCalls) > 0 {
			log.Printf("AI申请调用工具")

			for _, tc := range choice.ToolCalls {

				var req hubV2.ExpandedActionReq
				_ = json.Unmarshal([]byte(tc.FunctionCall.Arguments), &req)
				req.FixedActionReq.ActionCodes = []string{tc.FunctionCall.Name}
				log.Printf("正在执行工具: %s", tc.FunctionCall.Name)

				res := syncDispatcher.Execute(&req)
				log.Printf("工具执行结果: %v", res)

				// 先把包含ToolID（结果ID）的结果加入到history中
				history = append(history, llms.TextParts(llms.ChatMessageTypeAI, choice.Content))

				// 然后放入工具执行的结果
				history = append(history, llms.MessageContent{
					Role: llms.ChatMessageTypeTool,
					Parts: []llms.ContentPart{
						llms.ToolCallResponse{
							ToolCallID: tc.ID, // 必须匹配ID
							Name:       tc.FunctionCall.Name,
							Content:    res,
						},
					},
				})
				log.Printf("生成得到的历史消息为: %v", history[len(history)-1])

			}

			// 然后把执行结果推送到前端
			_, err := llm.GenerateContent(c.Request.Context(), history,
				llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
					content := string(chunk)
					aiRespBuilder.WriteString(content)
					c.SSEvent("message", gin.H{
						"content": content,
					})
					c.Writer.Flush()
					return nil
				}),
			)
			if err != nil {
				log.Printf("LLM返回结果错误: %s", err)
				sse_resp.SSEError(c, err.Error())
				return
			}

		} else {
			log.Printf("LLM正常回复")

			_, err := llm.GenerateContent(
				c.Request.Context(),
				history, // 注意是[]llms.MessageContent类型, 所以是要把整个history塞进去
				llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
					content := string(chunk)
					aiRespBuilder.WriteString(content)
					c.SSEvent("message", gin.H{
						"content": content,
					})
					c.Writer.Flush()
					return nil
				}),
			)
			if err != nil {
				sse_resp.SSEError(c, err.Error())
				t.Errorf("对话推送失败: %s", err)

				for idx, msg := range history {
					fmt.Printf("[%v] %#v\n", idx+1, msg)
				}

				return
			}
		}

		if isFirstChat {
			hub.PersistChan <- &hubV2.ChatMessage{
				ChatID:  req.ID,
				Type:    llms.ChatMessageTypeSystem,
				Content: systemPrompt,
			}
		}

		// 异步存储用户消息 // 一定要成功收到回复后再保存用户对话
		hub.PersistChan <- &hubV2.ChatMessage{
			ChatID:  req.ID,
			Type:    llms.ChatMessageTypeHuman,
			Content: req.Message,
		}

		// 最后把AI的回答放入数据库中
		hub.PersistChan <- &hubV2.ChatMessage{
			ChatID:  req.ID,
			Type:    llms.ChatMessageTypeAI,
			Content: aiRespBuilder.String(),
		}

		sse_resp.SSEDone(c, "对话推送已结束")
	})

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	ticker := time.NewTicker(5 * time.Second)
	defer cancel()
	defer ticker.Stop()
	runHTTPOnce := make(chan bool, 1)
	runHTTPOnce <- true

	// 准备Http Server以便协程启动和关闭服务
	addr := "0.0.0.0:7980"
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// 准备监听系统信号量, 拦截Ctrl C并优雅地关闭服务
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM) // 监听Ctrl C信号和生产环境常用的一个信号
	// Interrupt 用户按 Ctrl+C 时触发
	// SIGTERM 系统发送终止请求时触发

	for {
		select {
		case <-ctx.Done():
			log.Printf("预定的休眠时间已到达, 延迟5秒关闭服务")
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer shutdownCancel()

			if err := srv.Shutdown(shutdownCtx); err != nil {
				log.Fatalf("服务关闭失败: %s", err)
			}
			log.Printf("服务已关闭")
			goto End
		case <-quit: // 等待信号
			log.Printf("监听到程序退出信号")
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 1*time.Second)
			defer shutdownCancel()
			if err := srv.Shutdown(shutdownCtx); err != nil {
				log.Fatalf("服务关闭失败: %s", err)
			}
			log.Printf("HTTP服务已关闭")
			goto End

		case <-runHTTPOnce:
			go func() {
				if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Fatalf("启动服务失败: %s", err)
				}
			}()
			log.Printf("服务已启动, 请访问 %v/chat", addr)
		case <-ticker.C:
			// log.Printf("当前时间为: %v", time.Now().Format("2006-01-02 15:04:05"))
		}
	}
End:
	log.Printf("等待一秒关闭其他服务")
	hub.Quit()
	time.Sleep(1 * time.Second)
	return
}

// 第九步: 改为从数据库中取出MsgType

func _TestMsgTypeDirectQuery(t *testing.T) {
	var hub = messageHub{
		db:          db,
		PersistChan: make(chan *hubV2.ChatMessage, 16),
		quit:        make(chan struct{}, 1),
	}
	go hub.Persistor()
	defer hub.Quit()
	defer close(hub.PersistChan)

	r := gin.Default()
	// 允许浏览器的CORS请求
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"POST", "GET", "OPTIONS", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 初始化对话
	llm, err := openai.New(
		openai.WithBaseURL(config.API.BaseURL),
		openai.WithToken(config.API.APIKey),
		openai.WithModel(config.API.ModelName),
	)
	if err != nil {
		t.Errorf("创建LLM实例失败: %s", err)
		return
	}

	// 定义聊天API
	r.POST("/chat", func(c *gin.Context) {
		var req msgWithID
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		var isFirstChat bool // 如果用户是第一次聊天, 则返回UUID
		if req.ID == "" {
			req.ID = uuid.New().String()
			isFirstChat = true
		}

		var history []llms.MessageContent
		var systemPrompt string
		if isFirstChat {
			systemToken := 0
			systemPrompt, systemToken = renderTaskCreateString(isFirstChat)
			log.Printf("系统提示词Token预计消耗为%v", systemToken)

			history = hub.GetHistoryWithBudgetV2(req.ID, 50, 8192-systemToken)
		} else {
			history = hub.GetHistoryWithBudgetV2(req.ID, 50, 8192)
		}

		if isFirstChat { // 仅当是第一次聊天才把LLM系统提示词放进去
			history = append(
				history,
				llms.TextParts(llms.ChatMessageTypeSystem, systemPrompt))
		}

		// 将当前用户的对话加入到上下文
		usrMsg := llms.TextParts(llms.ChatMessageTypeHuman, req.Message)
		history = append(
			history,
			usrMsg)

		// 然后告诉AI有哪些工具可以使用
		resp, err := llm.GenerateContent(context.Background(), history, llms.WithTools(
			syncDispatcher.ExportStaticTools(),
		))
		if err != nil {
			log.Printf("Agent Tool提供失败: %v", err)
			response.ServiceErrorResp(err.Error(), c)
			return
		}
		choice := resp.Choices[0]

		sse_resp.SetSSEHeaders(c) // 设置请求体并刷新缓冲区
		if isFirstChat {
			sse_resp.SSEInit(c, req.ID)
		}

		// 设置请求头和AI响应字符串变量
		var aiRespBuilder strings.Builder // 缓存AI响应

		// 判断AI是否发出了工具调用申请
		if len(choice.ToolCalls) > 0 {
			log.Printf("AI申请调用工具")

			for _, tc := range choice.ToolCalls {

				var req hubV2.ExpandedActionReq
				_ = json.Unmarshal([]byte(tc.FunctionCall.Arguments), &req)
				req.FixedActionReq.ActionCodes = []string{tc.FunctionCall.Name}
				log.Printf("正在执行工具: %s", tc.FunctionCall.Name)

				res := syncDispatcher.Execute(&req)
				log.Printf("工具执行结果: %v", res)

				// 先把包含ToolID（结果ID）的结果加入到history中
				history = append(history, llms.TextParts(llms.ChatMessageTypeAI, choice.Content))

				// 然后放入工具执行的结果
				history = append(history, llms.MessageContent{
					Role: llms.ChatMessageTypeTool,
					Parts: []llms.ContentPart{
						llms.ToolCallResponse{
							ToolCallID: tc.ID, // 必须匹配ID
							Name:       tc.FunctionCall.Name,
							Content:    res,
						},
					},
				})
				log.Printf("生成得到的历史消息为: %v", history[len(history)-1])

			}

			// 然后把执行结果推送到前端
			_, err := llm.GenerateContent(c.Request.Context(), history,
				llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
					content := string(chunk)
					aiRespBuilder.WriteString(content)
					c.SSEvent("message", gin.H{
						"content": content,
					})
					c.Writer.Flush()
					return nil
				}),
			)
			if err != nil {
				log.Printf("LLM返回结果错误: %s", err)
				sse_resp.SSEError(c, err.Error())
				return
			}

		} else {
			log.Printf("LLM正常回复")

			_, err := llm.GenerateContent(
				c.Request.Context(),
				history, // 注意是[]llms.MessageContent类型, 所以是要把整个history塞进去
				llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
					content := string(chunk)
					aiRespBuilder.WriteString(content)
					c.SSEvent("message", gin.H{
						"content": content,
					})
					c.Writer.Flush()
					return nil
				}),
			)
			if err != nil {
				log.Printf("未知异常: %v", err)
				sse_resp.SSEError(c, err.Error())
				t.Errorf("对话推送失败: %s", err)

				for idx, msg := range history {
					fmt.Printf("[%v] %#v\n", idx+1, msg)
				}

				return
			}
		}

		if isFirstChat {
			hub.PersistChan <- &hubV2.ChatMessage{
				ChatID:  req.ID,
				Type:    llms.ChatMessageTypeSystem,
				Content: systemPrompt,
			}
		}

		// 异步存储用户消息 // 一定要成功收到回复后再保存用户对话
		hub.PersistChan <- &hubV2.ChatMessage{
			ChatID:  req.ID,
			Type:    llms.ChatMessageTypeHuman,
			Content: req.Message,
		}

		// 最后把AI的回答放入数据库中
		hub.PersistChan <- &hubV2.ChatMessage{
			ChatID:  req.ID,
			Type:    llms.ChatMessageTypeAI,
			Content: aiRespBuilder.String(),
		}

		sse_resp.SSEDone(c, "对话推送已结束")
	})

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	ticker := time.NewTicker(5 * time.Second)
	defer cancel()
	defer ticker.Stop()
	runHTTPOnce := make(chan bool, 1)
	runHTTPOnce <- true

	// 准备Http Server以便协程启动和关闭服务
	addr := "0.0.0.0:7980"
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// 准备监听系统信号量, 拦截Ctrl C并优雅地关闭服务
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM) // 监听Ctrl C信号和生产环境常用的一个信号
	// Interrupt 用户按 Ctrl+C 时触发
	// SIGTERM 系统发送终止请求时触发

	for {
		select {
		case <-ctx.Done():
			log.Printf("预定的休眠时间已到达, 延迟5秒关闭服务")
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer shutdownCancel()

			if err := srv.Shutdown(shutdownCtx); err != nil {
				log.Fatalf("服务关闭失败: %s", err)
			}
			log.Printf("服务已关闭")
			goto End
		case <-quit: // 等待信号
			log.Printf("监听到程序退出信号")
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 1*time.Second)
			defer shutdownCancel()
			if err := srv.Shutdown(shutdownCtx); err != nil {
				log.Fatalf("服务关闭失败: %s", err)
			}
			log.Printf("HTTP服务已关闭")
			goto End

		case <-runHTTPOnce:
			go func() {
				if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Fatalf("启动服务失败: %s", err)
				}
			}()
			log.Printf("服务已启动, 请访问 %v/chat", addr)
		case <-ticker.C:
			// log.Printf("当前时间为: %v", time.Now().Format("2006-01-02 15:04:05"))
		}
	}
End:
	log.Printf("等待一秒关闭其他服务")
	hub.Quit()
	time.Sleep(1 * time.Second)
	return
}

// 第十步: 迁移持久化管理器

var persistor *hubV2.LLMChatPersistor

func TestInitProductionPersistor(t *testing.T) {
	persistor = hubV2.NewLLMChatPersistor(db)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	select {
	case <-ctx.Done():
		t.Errorf("新的持久化管理器未能成功启动")
		return
	default:
		persistor.Start()
		log.Printf("新的持久化管理器已启动")
		return
	}
}

// 第十一步: 推送日志

func TestNewPersistor(t *testing.T) {
	var hub = messageHub{
		db:          db,
		PersistChan: make(chan *hubV2.ChatMessage, 16),
		quit:        make(chan struct{}, 1),
	}
	go hub.Persistor()
	defer hub.Quit()
	defer close(hub.PersistChan)

	r := gin.Default()
	// 允许浏览器的CORS请求
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"POST", "GET", "OPTIONS", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 初始化对话
	llm, err := openai.New(
		openai.WithBaseURL(config.API.BaseURL),
		openai.WithToken(config.API.APIKey),
		openai.WithModel(config.API.ModelName),
	)
	if err != nil {
		t.Errorf("创建LLM实例失败: %s", err)
		return
	}

	// 定义聊天API
	r.POST("/chat", func(c *gin.Context) {
		var req msgWithID
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		var isFirstChat bool // 如果用户是第一次聊天, 则返回UUID
		if req.ID == "" {
			req.ID = uuid.New().String()
			isFirstChat = true
		}

		var history []llms.MessageContent
		var systemPrompt string
		if isFirstChat {
			systemToken := 0
			systemPrompt, systemToken = renderTaskCreateString(isFirstChat)
			log.Printf("系统提示词Token预计消耗为%v", systemToken)

			history = hub.GetHistoryWithBudgetV2(req.ID, 50, 8192-systemToken)
		} else {
			history = hub.GetHistoryWithBudgetV2(req.ID, 50, 8192)
		}

		sse_resp.SetSSEHeaders(c) // 设置请求体并刷新缓冲区
		if isFirstChat {
			sse_resp.SSEInit(c, req.ID)
		}

		if isFirstChat { // 仅当是第一次聊天才把LLM系统提示词放进去
			history = append(
				history,
				llms.TextParts(llms.ChatMessageTypeSystem, systemPrompt))
		}

		// 将当前用户的对话加入到上下文
		usrMsg := llms.TextParts(llms.ChatMessageTypeHuman, req.Message)
		history = append(
			history,
			usrMsg)

		// 然后告诉AI有哪些工具可以使用
		c.SSEvent("thinking", "AI正在判断是否调用工具")
		c.Writer.Flush()

		resp, err := llm.GenerateContent(context.Background(), history, llms.WithTools(
			syncDispatcher.ExportStaticTools(),
		))
		if err != nil {
			log.Printf("Agent Tool提供失败: %v", err)
			response.ServiceErrorResp(err.Error(), c)
			return
		}
		choice := resp.Choices[0]

		// 设置请求头和AI响应字符串变量
		var aiRespBuilder strings.Builder // 缓存AI响应

		// 判断AI是否发出了工具调用申请
		if len(choice.ToolCalls) > 0 {
			log.Printf("AI申请调用工具")
			c.SSEvent("thinking", "后端正在响应AI的工具调用申请")
			c.Writer.Flush()

			for _, tc := range choice.ToolCalls {

				res := syncDispatcher.AtomicToolExecute(tc)

				// 先把包含ToolID（结果ID）的结果加入到history中
				history = append(history, llms.TextParts(llms.ChatMessageTypeAI, choice.Content))

				// 然后放入工具执行的结果
				history = append(history, llms.MessageContent{
					Role:  llms.ChatMessageTypeTool,
					Parts: res,
				})
				log.Printf("生成得到的历史消息为: %v", history[len(history)-1])

			}

			c.SSEvent("thinking", "工具调用处理完毕")
			c.Writer.Flush()

		} else {
			log.Printf("LLM正常回复")
			c.SSEvent("thinking", "AI决定不调用工具, 而是正常回复")
			c.Writer.Flush()
		}

		// 然后把执行结果推送到前端
		c.SSEvent("incoming", "开始推送消息流")
		c.Writer.Flush()

		_, err = llm.GenerateContent(c.Request.Context(), history,
			llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
				content := string(chunk)
				aiRespBuilder.WriteString(content)
				c.SSEvent("message", gin.H{
					"content": content,
				})
				c.Writer.Flush()
				return nil
			}),
		)
		c.Writer.Flush() // 以防还有消息留在缓冲区

		if err != nil {
			log.Printf("LLM返回结果错误: %s", err)
			sse_resp.SSEError(c, err.Error())
			return
		}

		if isFirstChat {
			_ = persistor.AtomicPush(&hubV2.ChatMessage{
				ChatID:  req.ID,
				Type:    llms.ChatMessageTypeSystem,
				Content: systemPrompt,
			})
		}

		// 异步存储用户消息 // 一定要成功收到回复后再保存用户对话
		_ = persistor.AtomicPush(&hubV2.ChatMessage{
			ChatID:  req.ID,
			Type:    llms.ChatMessageTypeHuman,
			Content: req.Message,
		})

		// 最后把AI的回答放入数据库中
		_ = persistor.AtomicPush(&hubV2.ChatMessage{
			ChatID:  req.ID,
			Type:    llms.ChatMessageTypeAI,
			Content: aiRespBuilder.String(),
		})

		sse_resp.SSEDone(c, "对话推送已结束")
	})

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	ticker := time.NewTicker(5 * time.Second)
	defer cancel()
	defer ticker.Stop()
	runHTTPOnce := make(chan bool, 1)
	runHTTPOnce <- true

	// 准备Http Server以便协程启动和关闭服务
	addr := "0.0.0.0:7980"
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// 准备监听系统信号量, 拦截Ctrl C并优雅地关闭服务
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM) // 监听Ctrl C信号和生产环境常用的一个信号
	// Interrupt 用户按 Ctrl+C 时触发
	// SIGTERM 系统发送终止请求时触发

	for {
		select {
		case <-ctx.Done():
			log.Printf("预定的休眠时间已到达, 延迟5秒关闭服务")
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer shutdownCancel()

			if err := srv.Shutdown(shutdownCtx); err != nil {
				log.Fatalf("服务关闭失败: %s", err)
			}
			log.Printf("服务已关闭")
			goto End
		case <-quit: // 等待信号
			log.Printf("监听到程序退出信号")
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 1*time.Second)
			defer shutdownCancel()
			if err := srv.Shutdown(shutdownCtx); err != nil {
				log.Fatalf("服务关闭失败: %s", err)
			}
			log.Printf("HTTP服务已关闭")
			goto End

		case <-runHTTPOnce:
			go func() {
				if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Fatalf("启动服务失败: %s", err)
				}
			}()
			log.Printf("服务已启动, 请访问 %v/chat", addr)
		case <-ticker.C:
			// log.Printf("当前时间为: %v", time.Now().Format("2006-01-02 15:04:05"))
		}
	}
End:
	log.Printf("等待一秒关闭其他服务")
	hub.Quit()
	time.Sleep(1 * time.Second)
	return
}

func TestStopPersistor(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	select {
	case <-ctx.Done():
		t.Errorf("新的持久化管理器未能成功关闭")
		return
	default:
		persistor.Stop()
		log.Printf("新的持久化管理器已关闭")
		return
	}
}
