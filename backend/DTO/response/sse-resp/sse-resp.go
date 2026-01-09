package sse_resp

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// SetSSEHeaders 设置SSE响应头(自动清空缓冲区)
func SetSSEHeaders(c *gin.Context) (http.Flusher, bool) {
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := c.Writer.(http.Flusher)
	flusher.Flush()
	return flusher, ok
}

// SSEInit 用于通知客户端SSE路由可以开始传输数据(不自动清空缓冲区)
func SSEInit(c *gin.Context, msg any) {
	c.SSEvent("init", msg)
}

// SSEData 发送数据(自动清空缓冲区)
func SSEData(c *gin.Context, data any) {
	c.SSEvent("data", data)
	c.Writer.Flush()
}
func SSEHistory(c *gin.Context, data any) {
	c.SSEvent("history", data)
	c.Writer.Flush()
}
func SSERealtime(c *gin.Context, data any) {
	c.SSEvent("realtime", data)
	c.Writer.Flush()
}
func SSEError(c *gin.Context, msg any) {
	c.SSEvent("error", msg)
	c.Writer.Flush()
}

// SSEDone 用于通知客户端SSE路由传输完成(自动清空缓冲区)
func SSEDone(c *gin.Context, msg any) {
	c.SSEvent("done", msg)
	c.Writer.Flush()
}

func SSEDate(c *gin.Context, date time.Time) {
	c.SSEvent("date", date.Format("2006-01-02 15:04:05"))
	c.Writer.Flush()
}
