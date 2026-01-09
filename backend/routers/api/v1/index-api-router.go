package v1

import (
	"backend/tools"
	"time"

	"github.com/gin-gonic/gin"
)

func LayoutAPIRouterInit(appCtx *tools.AppContext, r *gin.RouterGroup) {
	indexRouter := r.Group("/layout")

	{
		indexRouter.GET("/index-footer", func(c *gin.Context) {
			// log.Printf("页脚信息API接口接收到请求")

			c.JSON(200, gin.H{
				"author":  "SyYhunfhds && Desloratadine",
				"version": "1.4.3",
				"copyright": map[string]any{
					"license": "MIT License",
					"year":    time.Now().Year(),
				},
			})
		})
	}
}
