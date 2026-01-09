package v2

import (
	"backend/DTO/response"
	sse_resp "backend/DTO/response/sse-resp"
	hubV2 "backend/hubs/v2"
	"backend/tools"
	"context"
	"time"

	"github.com/creasty/defaults"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type alertPuber struct {
	// Interval 消息推送间隔, 默认值是1000(ms)
	Interval int `form:"-" json:"-" default:"1000"`
	// BufferSize 推送缓冲区大小, 默认值是16
	BufferSize int `form:"-" json:"-" yaml:"-" xml:"-" default:"16"`
	// Timeout 客户端注册超时时间, 默认值是3000(ms), 也即3秒
	Timeout int `form:"timeout" json:"timeout" default:"3000" binding:"omitempty"`
}

type AlertPusherController struct {
	log *zap.SugaredLogger

	subscriber *hubV2.AlarmPusherHub
}

func NewAlertPusherCtrl(appCtx *tools.AppContext, hubs *hubV2.HubContext) *AlertPusherController {
	return &AlertPusherController{
		log:        appCtx.SimpleLog,
		subscriber: hubs.AlarmPusher,
	}
}

func (ctrl *AlertPusherController) pusher() {

}

func (ctrl *AlertPusherController) PusherForGin() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req alertPuber
		_ = defaults.Set(&req)
		if err := c.ShouldBind(&req); err != nil {
			response.BadReqResp(c)
			return
		}
		ctrl.log.Infof("告警推送路由请求参数: %#v", req)

		client := hubV2.NewAlarmClient(req.BufferSize)

		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(req.Timeout)*time.Millisecond)
		defer cancel()

		// 注册客户端
		select {
		case ctrl.subscriber.Register <- client:
			// 注册成功
		case <-ctx.Done():
			// 注册超时
			response.ServiceErrorResp("注册超时", c)
			return
		case <-c.Request.Context().Done():
			// 客户端主动取消请求
			return
		}

		flusher, ok := sse_resp.SetSSEHeaders(c)
		if !ok {
			response.ServiceErrorResp("SSE服务异常", c)
			return
		}
		flusher.Flush()

		sse_resp.SSEInit(c, "已注册告警推送客户端")
		c.Writer.Flush()

		ticker := time.NewTicker(time.Duration(req.Interval) * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-c.Request.Context().Done():
				// 停止服务
				goto Clean
			case msg := <-client.Chan:
				c.SSEvent("message", gin.H{"message": msg})
				c.Writer.Flush()

				/*
					// 丢弃数据
						select {
						case <-ticker.C:
							c.SSEvent("message", gin.H{"message": msg})
							c.Writer.Flush()
						default:
							continue
						}
				*/
				continue
			case <-ticker.C:
				sse_resp.SSEDate(c, time.Now())
				continue
			}
		}
	Clean:
		ctrl.subscriber.Unregister <- client
		sse_resp.SSEDone(c, "已结束告警消息推送")
	}
}
