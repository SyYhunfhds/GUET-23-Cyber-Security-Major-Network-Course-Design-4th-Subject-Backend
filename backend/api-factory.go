package main

import (
	"backend/middlewares"
	apiV1 "backend/routers/api/v1"
	apiV2 "backend/routers/api/v2"
	"time"

	"github.com/gin-gonic/gin"
)

var APIDone = make(chan struct{}, 1)

func APIRegister(r *gin.Engine) {
	defer func() {
		APIDone <- struct{}{}
		AppCtx.SimpleLog.Infof("API服务已完成初始化")
		close(APIDone)
	}()

	for {
		select {
		case <-hubsDone:
			r.Use(middlewares.InspectPath(AppCtx))

			// 注册路由
			_ = r.Group("/")
			apiRG := r.Group("/api")
			apiRGV1 = apiRG.Group("/v1")
			apiRGV2 := apiRG.Group("/v2")

			// apiV1.AuthAPIRouterInit(AppCtx, apiRGV1)
			apiV1.LayoutAPIRouterInit(AppCtx, apiRGV1)
			// apiV1.CaptRouterInit(AppCtx, apiRGV1)

			apiV2.PusherRouterInit(AppCtx, apiRGV2, Hubs.Pusher)
			apiV2.AgentMgrRouter(AppCtx, apiRGV2, Hubs.MonitorManager)
			apiV2.JobRouterInit(AppCtx, apiRGV2, Hubs.TaskHub, Hubs.TaskPusher)
			apiV2.ActionRouterInit(AppCtx, apiRGV2, Hubs.TaskHub, Hubs.TaskPusher)
			apiV2.LLMChatRouterInit(AppCtx, apiRGV2, HubContext)
			apiV2.AlarmRouterInit(AppCtx, apiRGV2, HubContext)

			AppCtx.SimpleLog.Infof("Gin路由初始化完毕, 可以开启HTTP/S服务")
			return
		default:
			AppCtx.SimpleLog.Infof("等待数据Pusher服务启动完毕")
			time.Sleep(time.Millisecond * 5000)
		}
	}
}
