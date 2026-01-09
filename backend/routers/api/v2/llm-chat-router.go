package v2

import (
	controllerV2 "backend/controllers/v2"
	hubV2 "backend/hubs/v2"
	"backend/middlewares"
	"backend/tools"

	"github.com/gin-gonic/gin"
)

func LLMChatRouterInit(appCtx *tools.AppContext, rg *gin.RouterGroup, hubs *hubV2.HubContext) {
	chatCtrl := controllerV2.NewLLMChatController(appCtx, hubs)

	apiRG := rg.Group("/chat")
	{
		apiRG.GET("/", chatCtrl.OneTimeChatForGin())
		apiRG.POST("/",
			middlewares.InspectBody(appCtx),
			chatCtrl.OneTimeChatForGin())

		apiRG.DELETE("/delete", chatCtrl.DeleteChatForGin())

		apiRG.GET("/history", chatCtrl.GetHistoryMessagesForGin())
		apiRG.POST("/history", chatCtrl.GetHistoryMessagesForGin())

		// 获取历史对话
		apiRG.GET("/list", chatCtrl.GetChatListForGin())
		apiRG.POST("/list", chatCtrl.GetChatListForGin())
	}
}
