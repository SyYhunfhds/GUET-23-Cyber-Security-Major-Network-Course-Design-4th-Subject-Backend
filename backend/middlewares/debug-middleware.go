package middlewares

import (
	"backend/tools"
	"bytes"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

const maxReaderLimit = 1024 * 1024 * 1 // 1MB

// TODO InspectBody存在空指针BUG, 原因不明

func InspectBody(appCtx *tools.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxReaderLimit)
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, errors.New("请求体过大"))
			return
		}

		appCtx.SimpleLog.Infof("请求体: %s", string(body))
		c.Request.Body = io.NopCloser(bytes.NewBuffer(body)) // 把数据放回去
		c.Next()
	}
}
func InspectPath(appCtx *tools.AppContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		appCtx.SimpleLog.Infof("请求路径: %s", c.Request.URL.Path)
		c.Next()
	}
}
