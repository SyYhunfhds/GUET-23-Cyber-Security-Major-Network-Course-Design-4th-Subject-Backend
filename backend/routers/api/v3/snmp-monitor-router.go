package v2

import (
	controllV2 "backend/controllers/v2"
	hubV2 "backend/hubs/v2"
	"backend/middlewares"
	"backend/tools"

	"github.com/gin-gonic/gin"
)

func PusherRouterInit(
	appCtx *tools.AppContext, rg *gin.RouterGroup,
	pusherHub *hubV2.MetricPusherHub,
) {
	pusher := controllV2.NewSNMPPusherCtrl(appCtx, pusherHub)

	api := rg.Group("/push")
	{
		api.POST("/metric/:agentId",
			middlewares.InspectBody(appCtx),
			pusher.SingleMetricPusher(),
		)
		api.GET("/metric/:agentId",
			middlewares.InspectBody(appCtx),
			pusher.SingleMetricPusher())
	}
}
