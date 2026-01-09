package v2

import (
	"backend/DTO/response"
	sse_resp "backend/DTO/response/sse-resp"
	hubV2 "backend/hubs/v2"
	svcV2 "backend/services/v2"
	"backend/tools"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type PusherExt struct {
	// Interval 推送间隔(单位：毫秒）
	Interval int `form:"interval" json:"interval"`

	svcV2.HistoryReq
}

func (req *PusherExt) PostInit() {
	if req.Interval <= 0 {
		req.Interval = 1000
	}
	req.HistoryReq.PostInit()
}

type SNMPPusherCtrl struct {
	clientHub *hubV2.MetricPusherHub

	metricSvc *svcV2.MetricService

	db  *gorm.DB
	log *zap.SugaredLogger
}

func NewSNMPPusherCtrl(appCtx *tools.AppContext, hub *hubV2.MetricPusherHub) *SNMPPusherCtrl {
	return &SNMPPusherCtrl{
		clientHub: hub,

		db:  appCtx.DB,
		log: appCtx.SimpleLog,

		metricSvc: svcV2.NewMetricService(appCtx.DB),
	}
}

func (ctrl *SNMPPusherCtrl) SingleMetricPusher() gin.HandlerFunc {
	return func(c *gin.Context) {
		/*
			defer func() {
					if err := recover(); err != nil {
						ctrl.log.Errorf("panic: %v", err)

						c.SSEvent("error", "后端Panic")
						c.Writer.Flush()
						return
					}
				}()
		*/

		agentIdStr := c.Param("agentId")
		ctrl.log.Infof("AgentId: %s", agentIdStr)
		agentId, err := strconv.Atoi(agentIdStr)
		if err != nil {
			response.BadReqRespWithData("Invalid agentId", nil, c)
			return
		}
		var reqBody PusherExt
		if err := c.ShouldBind(&reqBody); err != nil {
			response.BadReqResp(c)
			return
		}
		reqBody.PostInit()

		client := hubV2.NewClient(uint(agentId), 0)
		// 出现通道阻塞
		ctrl.log.Infof("正在为当前请求注册客户端")
		/*
			这里会出现空指针异常，看日志应该是MetricPusherHub实例初始化失败
		*/
		switch {
		case client == nil:
			response.ServiceErrorResp("客户端实例初始化失败", c)
			return
		case ctrl.clientHub == nil:
			response.ServiceErrorResp("推送服务实例初始化失败", c)
			return
		case ctrl.clientHub.C == nil:
			response.ServiceErrorResp("推送服务缓存初始化失败", c)
			return
		}
		ctrl.clientHub.Register <- client
		_, ok := sse_resp.SetSSEHeaders(c)
		if !ok {
			response.ServiceErrorResp("SSE服务异常", c)
			return
		}
		sse_resp.SSEInit(c, "准备开始推送数据")
		c.Writer.Flush()

		isRetry := c.GetHeader("X-SSE-Retry") == "true"

		if !isRetry {
			historyReq := reqBody.HistoryReq
			history, err := ctrl.metricSvc.GetHistoryMetric(&historyReq)
			if err != nil {
				response.ServiceErrorResp("获取历史数据失败", c)
				return
			} else {
				c.SSEvent("history", history)
				c.Writer.Flush()
			}
			ctrl.log.Infof("已获得并推送历史数据")
		}

		ticker := time.NewTicker(time.Duration(reqBody.Interval) * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-c.Request.Context().Done():
				ctrl.clientHub.Unregister <- client
				return

			case msg := <-client.Chan:
				// ctrl.log.Infof("AgentId: %d, Metric: %v", agentId, msg)
				sse_resp.SSEData(c, msg)
			case <-ticker.C:
				// ctrl.log.Infof("AgentId: %d, Ticker", agentId)
				sse_resp.SSEDate(c, time.Now())
			}
		}
	}
}
