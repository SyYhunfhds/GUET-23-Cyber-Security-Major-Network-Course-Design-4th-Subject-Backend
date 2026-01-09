package v2

import (
	ctrlV2 "backend/controllers/v2"
	hubV2 "backend/hubs/v2"
	"backend/tools"

	"github.com/gin-gonic/gin"
)

func ActionRouterInit(appCtx *tools.AppContext, rg *gin.RouterGroup, TaskHub *hubV2.JobHub,
	TaskPusherHub *hubV2.TaskResultPusherHub,
) {
	tc := ctrlV2.NewTaskController(appCtx, TaskHub, TaskPusherHub)

	apiRG := rg.Group("/action")
	{
		apiRG.GET("/list", tc.GetAvailFixedActionCodesForGin())
	}
}

func JobRouterInit(appCtx *tools.AppContext, rg *gin.RouterGroup, TaskHub *hubV2.JobHub,
	TaskPusherHub *hubV2.TaskResultPusherHub,
) {
	tc := ctrlV2.NewTaskController(appCtx, TaskHub, TaskPusherHub)

	apiRG := rg.Group("/job")
	{
		apiRG.GET("/info", tc.GetTaskForGin())
		apiRG.GET("/list", tc.GetTaskListForGin())
		apiRG.POST("/create",
			// middlewares.InspectBody(),
			tc.CreateTaskForGin(),
		)
		apiRG.GET("/stream", tc.ResultStreamForGin())
	}
}
