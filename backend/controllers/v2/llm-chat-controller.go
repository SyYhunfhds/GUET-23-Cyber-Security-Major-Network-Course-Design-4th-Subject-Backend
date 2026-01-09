package v2

import (
	"backend/DTO/response"
	sse_resp "backend/DTO/response/sse-resp"
	"backend/common"
	hubV2 "backend/hubs/v2"
	"backend/pkg/tokenizer"
	"backend/services/v2/forLLM"
	"backend/tools"
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/flosch/pongo2/v6"
	"github.com/gin-gonic/gin"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
	"go.uber.org/zap"
)

const promptTplPath = "templates/prompts/tpl-task-create.md"

var promptTpl = pongo2.Must(pongo2.FromFile(promptTplPath))

var (
	ErrHistoryMessagesFetchFailed = errors.New("历史消息获取失败")
	ErrChatListFetchFailed        = errors.New("聊天列表获取失败")
	ErrChatDeleteFailed           = errors.New("对话删除失败")

	ErrInvalidChat = errors.New("对话不存在")
)

type LLMChatController struct {
	log *zap.SugaredLogger
	llm *openai.LLM

	agentMgrSvc *forLLM.AgentMgrService
	msgSvc      *forLLM.MessageService

	dispatcher4LLM *hubV2.SyncDispatcher4LLM
	executor       *hubV2.AgentExecutor
	persistor      *hubV2.LLMChatPersistor
}

func NewLLMChatController(appCtx *tools.AppContext, hubCtx *hubV2.HubContext) *LLMChatController {
	return &LLMChatController{
		log: appCtx.SimpleLog,
		llm: appCtx.LLM,

		agentMgrSvc: forLLM.NewAgentMgrService(appCtx.DB),
		msgSvc:      forLLM.NewMessageService(appCtx.DB),

		dispatcher4LLM: hubCtx.SyncActionDispatcher,
		executor:       hubCtx.AgentExecutor,
		persistor:      hubCtx.ChatPersistor,
	}
}

// 一些辅助方法

func (cc *LLMChatController) renderPrompt() (prompt string, token int, err error) {
	// cc.log.Infof("正在渲染系统提示词...")

	agents, err := cc.agentMgrSvc.GetAgentList()
	if err != nil {
		return "", 0, err
	}
	// cc.log.Infof("已获取%d个agents信息", len(agents))

	jsonBytes, err := json.Marshal(agents)
	if err != nil {
		return "", 0, err
	}

	fixedActions := cc.executor.AvailFixedCodes
	cc.log.Infof("已获取%d个fixed_actions信息, 内容为:\n%v",
		len(fixedActions), fixedActions)
	// cc.log.Infof("模板渲染指针为: %#v", promptTpl)
	renderedTpl, err := promptTpl.Execute(pongo2.Context{
		"agents":        string(jsonBytes),
		"fixed_actions": fixedActions,
	})
	if err != nil {
		// cc.log.Errorf("系统提示词渲染失败: %v", err)
		return "", 0, err
	}
	// cc.log.Infof("系统提示词已渲染, 词数: %d, 内容为%v", tokenizer.GetTokenCount(renderedTpl), renderedTpl)

	return renderedTpl, tokenizer.GetTokenCount(renderedTpl), nil
}

// initNewChat 如果是用户请求不包含chat_id或字段为空字符串, 那么就执行这个方法, 来新建一个聊天上下文
func (cc *LLMChatController) initNewChat() (prompt string, chat []llms.MessageContent, err error) {
	prompt, _, err = cc.renderPrompt()
	// cc.log.Infof("系统提示词为: %s", prompt)
	if err != nil {
		cc.log.Errorf("系统提示词渲染失败: %v", err)
		return "", nil, err
	}

	chat = []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, prompt),
	}

	return prompt, chat, nil
}

// retrieveHistoryChat 获取历史聊天上下文
func (cc *LLMChatController) retrieveHistoryChat(chatID string) ([]llms.MessageContent, error) {
	res, err := cc.msgSvc.GetHistoryWithSystemPrompt(chatID, common.BudgetMaxToken)

	if err != nil {
		return nil, err
	}

	return res, nil
}

// oneTimeChat 一次性HTTP协议聊天请求, 集参数解析、消息发送、流推送、工具调用为一体
func (cc *LLMChatController) oneTimeChat(req *hubV2.ChatMessage, c *gin.Context) (any, error) {
	isFirstChat := req.ChatID == ""
	isReconnected := c.GetHeader("X-SSE-Retry") == "true"

	cc.log.Infof("是否为新对话: %v; 是否已经获得历史消息: %v", isFirstChat, isReconnected)

	req.PostInit() // 初始化生成对话ID

	var err error
	var prompt string
	var history []llms.MessageContent
	if isFirstChat {
		prompt, history, err = cc.initNewChat()
		cc.log.Infof("新对话创建请求: %#v", req)
	} else {
		history, err = cc.retrieveHistoryChat(req.ChatID)
		if len(history) == 0 {
			cc.log.Infof("来自[%v]的请求试图访问不存在的对话上下文", c.RemoteIP())
			sse_resp.SSEError(c, "对话不存在")
			return nil, ErrInvalidChat
		}
	}
	if err != nil {
		return nil, err
	}

	// cc.log.Infof("对话上下文为: %#v", history)

	flusher, ok := sse_resp.SetSSEHeaders(c) // 设置SSE请求头
	if !ok {
		sse_resp.SSEError(c, "SSE请求头设置失败")
		return nil, err
	}
	flusher.Flush()

	if isFirstChat {
		c.SSEvent("init", req.ChatID)
		c.Writer.Flush()
	}
	if !isReconnected && !isFirstChat { // 不是新对话, 且不是重连时获取历史消息
		historyMessages, err := cc.msgSvc.GetHistoryMessages(&forLLM.HistoryMsgReq{
			ChatID: req.ChatID,
		})
		if err != nil {
			cc.log.Infof("历史消息获取失败: %v", err)
			sse_resp.SSEError(c, "历史消息获取失败")
		} else if len(historyMessages) == 0 { // 如果对话ID有效, 但是没有历史消息, 则返回错误
			cc.log.Infof("来自[%v]的请求试图访问不存在的对话上下文", c.RemoteIP())
			sse_resp.SSEError(c, "对话不存在")
			return nil, ErrInvalidChat // 立即终止对话
		}
		sse_resp.SSEHistory(c, gin.H{
			"history": historyMessages,
		})
		cc.log.Infof("已获取%d条历史消息, 内容为: \n %v", len(historyMessages), historyMessages)
	}

	// 将当前用户的对话加入到上下文
	userMsg := llms.TextParts(llms.ChatMessageTypeHuman, req.Content)
	history = append(history, userMsg)

	// 然后告诉AI有哪些工具可以使用
	c.SSEvent("thinking", "AI正在判断是否调用工具")
	c.Writer.Flush()

	resp, err := cc.llm.GenerateContent(
		context.Background(), history, llms.WithTools(cc.executor.ExportStaticTools()),
	)
	if err != nil {
		sse_resp.SSEError(c, "Agent Tool提供失败, 这可能会影响Agent Tool Calling")
	} else if resp == nil {
		sse_resp.SSEError(c, "LLM返回结果为空")
		return nil, err
	}
	c.Writer.Flush()
	choice := resp.Choices[0]

	var aiRespBuilder strings.Builder

	// 判断AI是否发出Tool Call申请
	if len(choice.ToolCalls) > 0 {
		c.SSEvent("thinking", "AI正在调用Tool")
		c.Writer.Flush()

		for _, tc := range choice.ToolCalls {
			res := cc.executor.AtomicToolExecute(tc)

			history = append(history, llms.TextParts(llms.ChatMessageTypeAI, choice.Content))

			history = append(history, llms.MessageContent{Role: llms.ChatMessageTypeTool, Parts: res})
		}

		c.SSEvent("thinking", "AI正在分析Tool响应")
		c.Writer.Flush()
	}
	c.SSEvent("thinking", "AI正在生成回复")
	c.Writer.Flush()

	_, err = cc.llm.GenerateContent(
		context.Background(), history,
		llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
			content := string(chunk)
			aiRespBuilder.WriteString(content)
			c.SSEvent("message", gin.H{
				"message": content,
			})
			// c.SSEvent("message", aiRespBuilder.String()) // 为便于调试, 暂时先这样做了
			c.Writer.Flush()
			return nil
		}),
	)
	c.Writer.Flush()

	if err != nil {
		sse_resp.SSEError(c, "LLM回复生成失败")
		return nil, err
	}

	if isFirstChat {
		if err := cc.persistor.AtomicPush(&hubV2.ChatMessage{
			ChatID:  req.ChatID,
			Type:    llms.ChatMessageTypeSystem,
			Content: prompt,
		}); err != nil {
			sse_resp.SSEError(c, "system prompt保存失败")
			// 不保存后面的对话
			return nil, err
		}
	}

	if err = cc.persistor.AtomicPush(&hubV2.ChatMessage{
		ChatID:  req.ChatID,
		Type:    llms.ChatMessageTypeHuman,
		Content: req.Content,
	}); err != nil {
		sse_resp.SSEError(c, "用户消息保存失败")
	}
	c.SSEvent("log", "用户消息已保存")
	c.Writer.Flush()

	if err = cc.persistor.AtomicPush(&hubV2.ChatMessage{
		ChatID:  req.ChatID,
		Type:    llms.ChatMessageTypeAI,
		Content: aiRespBuilder.String(),
	}); err != nil {
		sse_resp.SSEError(c, "AI回复保存失败")
	}
	c.SSEvent("log", "AI回复已保存")
	c.Writer.Flush()

	sse_resp.SSEDone(c, "对话推送结束")

	return nil, nil
}

type deleteReq struct {
	ChatID string `form:"chat_id" json:"chat_id" binding:"omitempty" gorm:"column:chat_id;type:varchar(36)"`
}

func (cc *LLMChatController) deleteChat(req *deleteReq) error {
	err := cc.msgSvc.DeleteChat(req.ChatID)
	if err != nil {
		return ErrChatDeleteFailed
	}

	return nil
}

func (cc *LLMChatController) getHistoryMessages(req *forLLM.HistoryMsgReq) (any, error) {
	req.PostInit()
	cc.log.Infof("历史消息获取接口收到请求: %#v", req)

	res, err := cc.msgSvc.GetHistoryMessages(req)
	// cc.log.Infof("历史消息获取接口返回结果: %#v", res)
	if err != nil {
		return nil, ErrHistoryMessagesFetchFailed
	}

	return res, nil
}

// getChatList 对话列表获取接口
func (cc *LLMChatController) getChatList(req *forLLM.ChatListReq) (any, error) {
	req.PostInit()

	res, err := cc.msgSvc.GetChatList(req)
	if err != nil {
		return nil, ErrChatListFetchFailed
	}

	return res, nil
}

// 暴露给Gin服务的接口

func (cc *LLMChatController) OneTimeChatForGin() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req hubV2.ChatMessage
		/*
			```go
			type ChatMessage struct {
				ChatID  string `form:"chat_id" json:"chat_id" binding:"omitempty" gorm:"column:chat_id;type:varchar(36)"`
				Content string `form:"message" json:"message" binding:"required" gorm:"column:content;type:text"`
			}
			```
			```ts
			interface ChatMessage {
				chat_id?: string;
				message: string;
			}
			```
		*/

		if err := c.ShouldBind(&req); err != nil {
			response.BadReqResp(c)
			return
		}

		_, err := cc.oneTimeChat(&req, c)
		if err != nil {
			cc.log.Errorf("客户端[%v]在访问发送消息接口时发生异常: %v", c.RemoteIP(), err)
			return
		}

		// response.SuccessResp("消息发送成功", c)
		return
	}
}

func (cc *LLMChatController) GetChatListForGin() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req forLLM.ChatListReq
		/*
			type ChatListReq struct {
				// Page 页码, 默认为1
				Page int `form:"page" json:"page" binding:"omitempty"`
				// Size 每页数量, 默认为20
				Size int `form:"size" json:"size" binding:"omitempty"`

				// MaxTitleLength 最大标题长度, 默认且最高为50
				MaxTitleLength int `form:"max_title_length" json:"max_title_length" binding:"omitempty"`
			}

			interface ChatListReq {
				page?: number;
				size?: number;
				max_title_length?: number;
			}
		*/
		if err := c.ShouldBind(&req); err != nil {
			response.BadReqResp(c)
			return
		}

		res, err := cc.getChatList(&req)
		if err != nil {
			switch {
			case errors.Is(err, ErrChatListFetchFailed):
				response.DBErrorResp(err.Error(), c)
				return
			default:
				response.ServiceErrorResp("操作失败", c)
				return
			}
		}

		response.SuccessRespWithData("查询成功", res, c)
		return
	}
}

func (cc *LLMChatController) DeleteChatForGin() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req map[string]any

		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadReqResp(c)
			return
		}

		// 检查是不是只有chat_id键
		if len(req) != 1 {
			response.BadReqResp(c)
			return
		}

		var chatID string
		var v any
		if _, exists := req["chat_id"]; !exists {
			response.BadReqResp(c)
			return
		}
		v = req["chat_id"]
		if _, ok := v.(string); !ok { // 类型不对也要报错
			response.BadReqResp(c)
			return
		}
		chatID = v.(string)

		err := cc.msgSvc.DeleteChat(chatID)
		if err != nil {
			switch {
			case errors.Is(err, ErrChatDeleteFailed):
				response.DBErrorResp(err.Error(), c)
				return
			default:
				response.ServiceErrorResp("操作失败", c)
				return
			}
		}

		response.SuccessResp("对话已永久删除", c)
		return
	}
}

func (cc *LLMChatController) GetHistoryMessagesForGin() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req forLLM.HistoryMsgReq

		/*
			```go
			type HistoryMsgReq struct {
				MessageID uint   `json:"message_id" binding:"omitempty"`
				ChatID    string `form:"chat_id" json:"chat_id" binding:"required" gorm:"column:chat_id;type:varchar(36)"`
				Size      int    `form:"size" json:"size" binding:"omitempty"`
			}
			```

			```ts
			interface HistoryMsgReq {
				message__id?: number;

				chat_id: string;
				size?: number;
			}
			```
		*/

		if err := c.ShouldBind(&req); err != nil {
			response.BadReqResp(c)
			return
		}

		res, err := cc.getHistoryMessages(&req)
		if err != nil {
			response.DBErrorResp(err.Error(), c)
			return
		}

		response.SuccessRespWithData("查询成功", res, c)
		return
	}
}
