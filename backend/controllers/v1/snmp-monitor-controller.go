package v1

import (
	"backend/DTO"
	"backend/DTO/response"
	"backend/entity/monitor/v1"
	hubV1 "backend/hubs/v1"
	svcV1 "backend/services/v1"
	"backend/tools"
	"backend/tools/mq"
	"errors"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type durationDebug struct {
	// DurationTimes 间隔倍数, 针对毫秒设计
	DurationTimes int           `json:"duration_times" binding:"omitempty"`
	Duration      time.Duration `json:"duration" binding:"omitempty"`
	MaxCount      uint          `json:"max_count" binding:"omitempty"`
}

func (dd *durationDebug) PostInit() {
	if dd.DurationTimes <= 0 {
		dd.DurationTimes = 1000
	}
	dd.Duration = time.Duration(dd.DurationTimes) * time.Millisecond
	if dd.MaxCount <= 0 {
		dd.MaxCount = 10
	}
}

type SnmpMonitorController struct {
	log *zap.SugaredLogger

	hubs *hubV1.HubDispatcher

	sms            *svcV1.SnmpMonitorService
	monitorManager *mq.MonitorManagerCls
}

func NewSnmpMonitorController(appCtx *tools.AppContext, hubs *hubV1.HubDispatcher) *SnmpMonitorController {
	return &SnmpMonitorController{
		log:            appCtx.SimpleLog,
		sms:            svcV1.NewSnmpMonitorService(appCtx.DB),
		monitorManager: appCtx.MonitorManager,
		hubs:           hubs,
	}
}

func (smc *SnmpMonitorController) Probe(c *gin.Context) {

	response.OnImplResp("Agent探测接口(用于首次连接)", c)
	return
}

func (smc *SnmpMonitorController) SyncDispatcher() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req svcV1.SnmpAction
		var err error
		if err = c.ShouldBindJSON(&req); err != nil {
			response.BadReqResp(c)
			return
		}
		smc.log.Infof("同步式SNMP动作转发器请求参数: %v", req)

		var m v1.Monitor
		var agentKey mq.SimpleSnmpTarget

		agentKey.Id = req.Id
		agentKey.Target = req.Target
		// smc.log.Infof("代理SNMP请求参数(用于搜索缓存Monitor): %v", agentKey)
		m, err = smc.monitorManager.GetOrInit(&agentKey)
		// smc.log.Infof("获取监控器成功: %v; 当前缓存大小: %v", &m, smc.monitorAQ.Size())
		if m == nil {
			smc.log.Errorf("生成监控器失败: %v", err)
			response.ServiceErrorResp("SNMP客户端因未知原因而无法连接", c)
			return
		}
		if err = m.Connect(); err != nil {
			smc.log.Infof("连接SNMP失败: %v", err)
			response.ServiceErrorResp("SNMP连接失败", c)
			return
		}
		smc.log.Infof("已创建snmp socket会话")

		var result any
		if result, err = smc.sms.Act(&req, m); err != nil {
			smc.log.Errorf("同步式SNMP动作转发器失败: %v", err)
			if errors.As(err, &svcV1.ErrActionCodeNotSupport) {
				response.BadReqRespWithData("不支持该SNMP动作", nil, c)
				return
			}
			response.ServiceErrorResp("SNMP请求超时", c)
			return
		}

		// smc.log.Infof("同步式SNMP动作转发器返回结果: %v", result)

		response.SuccessRespWithData("操作成功", result, c)
		return
	}
}

func (smc *SnmpMonitorController) SSELogDemo() gin.HandlerFunc {
	return func(c *gin.Context) {
		flusher, ok := response.SetSSE(c) // 对SSE请求体猴戏的封装
		if !ok {
			response.ServiceErrorResp("SSE响应错误", c)
			return
		}
		smc.log.Infof("SSE响应头设置完毕")
		smc.log.Infof("缓冲区清空完毕")

		var req durationDebug
		if err := c.ShouldBind(&req); err != nil {
			response.BadReqResp(c)
			return
		}
		req.PostInit()
		flusher.Flush()

		clientChan := make(chan hubV1.DataMetricMsg, 16)
		if smc.hubs.MetricHub == nil {
			smc.log.Errorf("SSE客户端通道初始化失败")
			response.ServiceErrorResp("SSE客户端通道初始化失败", c)
			return
		}
		smc.log.Infof("SSE客户端扇出管理器确认初始化完毕")

		smc.hubs.MetricClientHub.Register <- clientChan
		smc.log.Infof("SSE客户端通道注册完毕")

		defer func() {
			smc.hubs.MetricClientHub.Unregister <- clientChan
		}()
		c.SSEvent("init", "客户端扇出通道初始化完毕，请等待数据推送")
		c.Writer.Flush()

		historyReq := &DTO.HistoryReq{
			HistoryReqCore: DTO.HistoryReqCore{
				FromWhen:   time.Now().Add(-time.Hour),
				ToWhen:     time.Now().Add(time.Hour * 24),
				MaxRecords: 1000,
			},
		}
		history, err := smc.sms.GetHistoryMetrics(historyReq)
		smc.log.Infof("获取历史数据成功, 共计%v条", len(history))
		// smc.log.Infof("历史数据内容为: %v", history)
		if err != nil {
			smc.log.Errorf("获取历史数据失败: %v", err)
		}
		c.SSEvent("message", "推送历史数据中")
		c.SSEvent("history", history)
		c.Writer.Flush()

		// ticker := time.NewTicker(req.DurationTimes)
		smc.log.Infof("准备接收推送数据")
		for i := uint(0); i < req.MaxCount; i++ {
			data := <-clientChan
			c.SSEvent("data", data)
			c.Writer.Flush()
		}

		c.SSEvent("done", "done")
		c.Writer.Flush()
		return
	}
}
