package v1

import (
	"backend/controllers/v1"
	"backend/tools"

	"github.com/gin-gonic/gin"
)

func AgentManagerRouter(appCtx *tools.AppContext, rg *gin.RouterGroup) {
	apiRG := rg.Group("/agent")

	amc := v1.NewAgentMSController(appCtx)

	{
		apiRG.POST("/list", amc.AgentList())
		apiRG.POST("/add", amc.CreateAgent)
	}
}
