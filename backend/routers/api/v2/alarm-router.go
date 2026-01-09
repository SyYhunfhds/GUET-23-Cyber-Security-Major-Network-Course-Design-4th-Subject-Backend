package v2

import (
	ctrlV2 "backend/controllers/v2"
	hubV2 "backend/hubs/v2"
	"backend/tools"

	"github.com/gin-gonic/gin"
)

func AlarmRouterInit(appCtx *tools.AppContext, rg *gin.RouterGroup, hubs *hubV2.HubContext) {
	apiRG := rg.Group("/alert")
	ctrl := ctrlV2.NewAlertPusherCtrl(appCtx, hubs)
	{
		apiRG.GET("/feed", ctrl.PusherForGin())
		apiRG.POST("/feed", ctrl.PusherForGin())
	}

}
