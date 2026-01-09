package response

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

var successMsg = "操作成功"

var ErrMsg = map[int]string{
	400: "参数错误",
	401: "身份认证失败",
	403: "权限不足",
	500: "服务错误",
}

type R struct {
	StatusCode int         `json:"status_code"`
	Msg        string      `json:"message"`
	Data       interface{} `json:"data"`
}

func Resp(status int, msg string, data interface{}, c *gin.Context) {
	r := R{
		StatusCode: status,
		Msg:        msg,
		Data:       data,
	}

	c.JSON(status, r)
	return
}

var SuccessResp = func(msg string, c *gin.Context) {
	if msg == "" {
		msg = successMsg
	}

	Resp(200, msg, nil, c)
	return
}
var SuccessRespWithData = func(msg string, data interface{}, c *gin.Context) {
	if msg == "" {
		msg = successMsg
	}

	Resp(200, msg, data, c)
	return
}

var ReqAcceptedResp = func(msg string, c *gin.Context) {
	if msg == "" {
		msg = "请求已接受"
	}

	Resp(202, msg, nil, c)
	return
}
var ReqAcceptedRespWithData = func(msg string, data interface{}, c *gin.Context) {
	if msg == "" {
		msg = "请求已接受"
	}

	Resp(202, msg, data, c)
	return
}

var BadReqResp = func(c *gin.Context) {
	Resp(400, ErrMsg[400], nil, c)
	return
}
var BadReqRespWithData = func(msg string, data interface{}, c *gin.Context) {
	if msg == "" {
		msg = ErrMsg[400]
	}

	Resp(400, msg, data, c)
	return
}
var AuthErrorResp = func(msg string, c *gin.Context) {
	if msg == "" {
		msg = ErrMsg[401]
	}

	Resp(400, msg, nil, c) // 这里设置为400是因为前端预设了对401的重定向处理逻辑
	return
}

var ForbiddenResp = func(msg string, c *gin.Context) {
	if msg == "" {
		msg = "权限不足"
	}

	Resp(403, msg, nil, c)
	return
}
var NotLoginResp = func(c *gin.Context) {
	ForbiddenResp("未登录", c)
	return
}

var ServiceErrorResp = func(msg string, c *gin.Context) {
	if msg == "" {
		msg = ErrMsg[500]
	}

	Resp(500, msg, nil, c)
	return
}

var DBErrorResp = func(msg string, c *gin.Context) {
	if msg == "" {
		msg = "数据库错误"
	}

	Resp(500, msg, nil, c)
	return
}

var OnImplResp = func(name string, c *gin.Context) {
	c.JSON(500, gin.H{
		"msg": fmt.Sprintf("接口%s未实现", name),
	})
	return
}

var SetSSE = func(c *gin.Context) (http.Flusher, bool) {
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := c.Writer.(http.Flusher)
	return flusher, ok
}
