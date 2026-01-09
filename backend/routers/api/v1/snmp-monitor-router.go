package v1

import (
	"backend/controllers/v1"
	v2 "backend/hubs/v1"
	"backend/middlewares"
	"backend/tools"

	"github.com/gin-gonic/gin"
)

func SnmpMonitorRouter(appCtx *tools.AppContext, hubs *v2.HubDispatcher, rg *gin.RouterGroup) {
	apiRG := rg.Group("/monitor")

	smc := v1.NewSnmpMonitorController(appCtx, hubs)
	{
		apiRG.POST("/probe", smc.Probe)
		apiRG.POST("/dispatcher", smc.SyncDispatcher())
		if gin.Mode() == gin.DebugMode {
			apiRG.GET("/demo",
				middlewares.InspectBody(appCtx),
				smc.SSELogDemo(),
			)
		}
	}
}
