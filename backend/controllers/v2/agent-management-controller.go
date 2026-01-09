package v2

import (
	"backend/DTO"
	"backend/DTO/response"
	hubV2 "backend/hubs/v2"
	svcV2 "backend/services/v2"
	"backend/tools"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AgentMgrController struct {
	log *zap.SugaredLogger

	agentMgr   *svcV2.AgentMgrService
	agentCache *hubV2.MonitorManager
}

func NewAgentMgrController(appCtx *tools.AppContext, monitorCache *hubV2.MonitorManager) *AgentMgrController {
	return &AgentMgrController{
		log:      appCtx.SimpleLog,
		agentMgr: svcV2.NewAgentMgrService(appCtx.DB),

		agentCache: monitorCache,
	}
}

func (amc *AgentMgrController) CreateAgent() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req DTO.NewAgentDTO
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadReqResp(c)
			return
		}
		req.PostInit()

		amc.agentCache.AgentCfgChan <- &req

		response.SuccessResp("操作成功", c)
		return
	}
}
func (amc *AgentMgrController) GetAgentList() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req DTO.CursorDTO
		if err := c.ShouldBindJSON(&req); err != nil {
			amc.log.Errorf("NMP客户端列表接口请求参数错误: %v", err)
			response.BadReqResp(c)
			return
		}
		req.PostInit()

		var result []DTO.SimpleAgentDTO
		var err error
		if result, err = amc.agentMgr.GetAgentListByCursorId(&req); err != nil {
			amc.log.Errorf("NMP客户端列表接口失败: %v", err)
			response.DBErrorResp("NMP客户端列表接口失败", c)
			return
		}

		response.SuccessRespWithData("查询成功", result, c)
		return
	}
}
