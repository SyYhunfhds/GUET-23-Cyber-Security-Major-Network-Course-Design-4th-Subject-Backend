package main

import (
	"backend/hubs/v1"
	"backend/tools"
	"backend/tools/mq"
	"os"
	"sync"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

var r *gin.Engine

var RedisStore sessions.Store

var AppCtx *tools.AppContext

var apiRGV1 *gin.RouterGroup

func InitCORS(r *gin.Engine) {
	c := cors.New(cors.Config{
		AllowOrigins: []string{
			"*",
		},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},

		// 准许携带的头, 必要的话把自定义请求头放进去
		AllowHeaders: []string{
			"Origin", "Content-Length", "Content-Type", "Authorization",
			"X-SSE-Retry",
		}, // "Authorization",

		// 暴露的头信息, 这个可以让前端js访问到
		ExposeHeaders: []string{"Content-Length"},

		// 凭证共享, 如果前端需要传递 cookie, 则必须设置为 true
		AllowCredentials: true,

		// 预检请求的缓存时间（秒）
		MaxAge: 12 * time.Hour,
	})

	r.Use(c)
}

func NewRouter() *gin.Engine {
	r = gin.Default()

	// 注册中间件
	InitCORS(r)
	AppCtx.SimpleLog.Infof("中间件注册完毕")

	mq.InitMonitorManager(AppCtx.DB)
	if mq.MonitorManager == nil {
		AppCtx.SimpleLog.Fatalf("Monitor缓存管理器初始化失败")
		os.Exit(1)
	}
	AppCtx.SimpleLog.Infof("各Channel管理器初始化完毕")

	return r
}

func AutoMonitorSvc() {
	wg := sync.WaitGroup{}

	activeCount := 0
	monitors := mq.MonitorManager.GetAllMonitors()
	for _, monitor := range monitors {
		if monitor.GetOSType() != "linux" {
			AppCtx.SimpleLog.Infof("暂不支持%s系统, 敬请期待", monitor.GetOSType())
			continue
		}
		_ = monitor.Connect() // 显式连接

		// 当前尚无自定义关闭协程的方法
		go v1.MetricStateHubInst.RunCollector(
			time.Second*1,
			monitor,
			&wg,
		)
		wg.Add(1)
		activeCount++
	}
	AppCtx.SimpleLog.Infof("已开始%v个异步采集服务", activeCount)

	wg.Wait()
}

func init() {
	AppCtx = tools.NewAppContext()
}
