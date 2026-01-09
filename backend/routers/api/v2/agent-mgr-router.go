package v2

import (
	controllerV2 "backend/controllers/v2"
	hubV2 "backend/hubs/v2"
	"backend/middlewares"
	"backend/tools"

	"github.com/gin-gonic/gin"
)

func AgentMgrRouter(
	appCtx *tools.AppContext, rg *gin.RouterGroup,
	agentMgrHub *hubV2.MonitorManager,
) {
	agentMgrCtrl := controllerV2.NewAgentMgrController(appCtx, agentMgrHub)

	apiRG := rg.Group("/agent")
	{
		apiRG.POST("/add", agentMgrCtrl.CreateAgent())
		apiRG.POST("/list", // api/v2/agent/list, POST
			middlewares.InspectBody(appCtx),
			agentMgrCtrl.GetAgentList(),
		)
	}
}
