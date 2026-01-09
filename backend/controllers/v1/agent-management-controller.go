package v1

import (
	"backend/DTO"
	"backend/DTO/response"
	"backend/services/v1"
	"backend/tools"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AgentMSController struct {
	logger *zap.SugaredLogger
	ams    *v1.AgentManagementService
	sms    *v1.SnmpMonitorService
}

func NewAgentMSController(appCtx *tools.AppContext) *AgentMSController {
	return &AgentMSController{
		logger: appCtx.SimpleLog,
		ams:    v1.NewAgentManagementService(appCtx.DB),
		sms:    v1.NewSnmpMonitorService(appCtx.DB),
	}
}

func (amc *AgentMSController) CreateAgent(c *gin.Context) {
	var req DTO.NewAgentDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadReqResp(c)
		return
	}
	req.PostInit()
	// amc.logger.Infof("NMP客户端请求参数: %v", req)

	if result, err := amc.sms.Probe(req); err != nil {
		amc.logger.Errorf("NMP客户端状态校验失败: %v", err)
		response.ServiceErrorResp("NMP客户端状态校验失败", c)
		return
	} else {
		req.OSType = result
	}

	if err := amc.ams.CreateAgent(&req); err != nil {
		amc.logger.Errorf("NMP客户端信息创建失败: %v", err)
		response.DBErrorResp("NMP客户端信息创建失败", c)
		return
	}

	response.SuccessResp("NMP客户端信息创建成功", c)
	return
}

func (amc *AgentMSController) AgentList() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req DTO.CursorDTO
		if err := c.ShouldBindJSON(&req); err != nil {
			amc.logger.Errorf("NMP客户端列表接口请求参数错误: %v", err)
			response.BadReqResp(c)
			return
		}
		amc.logger.Infof("NMP客户端列表接口请求参数: %v", req)
		req.PostInit()
		amc.logger.Infof("NMP客户端列表接口请求参数: %v", req)

		var result []DTO.SimpleAgentDTO
		var err error
		if result, err = amc.ams.GetAgentListByCursorId(&req); err != nil {
			amc.logger.Errorf("NMP客户端列表接口失败: %v", err)
			response.DBErrorResp("NMP客户端列表接口失败", c)
			return
		}

		response.SuccessRespWithData("查询成功", result, c)
		return
	}
}
