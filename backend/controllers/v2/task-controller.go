package v2

import (
	"backend/DTO/response"
	sse_resp "backend/DTO/response/sse-resp"
	hubV2 "backend/hubs/v2"
	svcV2 "backend/services/v2"
	"backend/tools"
	"backend/utilities"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// 异常

var (
	ErrTaskNotFound = errors.New("无法找到符合要求的任务")
)

type TaskController struct {
	log *zap.SugaredLogger

	taskHub    *hubV2.JobHub
	taskPusher *hubV2.TaskResultPusherHub
	taskSvc    *svcV2.JobService
}

func NewTaskController(appCtx *tools.AppContext,
	taskHub *hubV2.JobHub, taskPusher *hubV2.TaskResultPusherHub,
) *TaskController {
	return &TaskController{
		log:        appCtx.SimpleLog,
		taskHub:    taskHub,
		taskPusher: taskPusher,
		taskSvc:    svcV2.NewJobService(appCtx.DB),
	}
}

func (tc *TaskController) getTask(req *svcV2.JobAccurateQuery) (task *svcV2.DetailedJob, err error) {
	task, err = tc.taskSvc.GetJobByUUID(req.UUID)
	if err != nil {
		return &svcV2.DetailedJob{}, ErrTaskNotFound
	}
	return task, nil
}
func (tc *TaskController) GetTaskForGin() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req svcV2.JobAccurateQuery
		/*
			type JobAccurateQuery struct {
				UUID string `form:"uuid" json:"uuid" binding:"required"`
			}

			interface JobAccurateQuery {
				uuid: string
			}
		*/
		if err := c.ShouldBindQuery(&req); err != nil {
			response.BadReqResp(c)
			return
		}

		res, err := tc.getTask(&req)
		if err != nil {
			if errors.Is(err, ErrTaskNotFound) {
				c.JSON(http.StatusNotFound, response.R{
					StatusCode: http.StatusNotFound,
					Msg:        "找不到符合要求的任务信息",
					Data:       nil,
				})
				return
			}
			response.DBErrorResp("找不到符合要求的任务信息", c)
			return
		}

		response.SuccessRespWithData("操作成功", res, c)
		return
	}
}

func (tc *TaskController) createTask(req *svcV2.SimpleJob) (taskUUID string, err error) {
	req.PostInit()
	tc.log.Infof("新任务的UUID初始化为: %v", req.UUID)

	taskForChannel := &hubV2.Job{}
	utilities.Left2Right(req, taskForChannel)
	taskForChannel.PostInit()
	taskForChannel.ResultChan = tc.taskPusher.ResultChan

	err = tc.taskHub.Push(taskForChannel) // 如果数据库存储失败或任务压入失败就回滚
	if err != nil {
		return "", err
	}

	return req.UUID, nil
}
func (tc *TaskController) CreateTaskForGin() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req svcV2.SimpleJob
		/*
			type SimpleJob struct {
				// AgentId SNMP客户端ID, 必填, 并且不能为0或负数
				AgentId uint `json:"agent_id" bind:"required"`
				// UUID 任务标识, 以便前端精准更新任务状态; 不用填, 填了也给你覆盖
				UUID string `json:"uuid" bind:"omitempty"`
				// ActionCode 任务动作码; 可以不填, 但不填后端就不知道要干什么
				ActionCode StrArray `json:"action_code" bind:"omitempty"`
				// Intent 动作意图, 后端会存储动作意图到数据库中，留作备份和安全审计; 可以不填
				Intent string `json:"intent" binding:"omitempty"`

				// SpecializedAction 精准动作, 如GET、SET、Walk等, 如果选择这个接口那么一次只能执行一个动作; 可选
				SpecializedAction string `json:"specialized_action" bind:"omitempty"`
				// OIDs OID列表(都只能给一个动作用); 可选, 和SpecializedAction配合使用
				OIDs StrArray `json:"oids" bind:"omitempty"`
				// State 0: 等待, 1: 运行中, 2: 运行完成, 3: 运行失败, 4: 运行取消, 5: 运行异常退出; 可选, 填了也会被后端覆盖
				State int `json:"state" bind:"omitempty"`
			}

			interface SimpleJob {
			agent_id: number
			uuid?: string
			action_code?: string[]
			intent?: string
			specialized_action?: string
			oids?: string[]
			state?: number
			}
		*/
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadReqResp(c)
			return
		}

		taskUUID, err := tc.createTask(&req)
		// tc.log.Infof("任务创建结束, 任务UUID为: %v", taskUUID)
		if err != nil {
			tc.log.Errorf("创建任务失败: %v", err)
			response.ServiceErrorResp("创建任务失败", c)
			return
		}

		response.ReqAcceptedRespWithData("请求已接受", taskUUID, c)
		return
	}
}

func (tc *TaskController) availFixedActionCodes() (actionCodes map[string]string, err error) {
	return tc.taskHub.Executor.AvailFixedCodes, nil
}
func (tc *TaskController) GetAvailFixedActionCodesForGin() gin.HandlerFunc {
	return func(c *gin.Context) {
		actionCodes, err := tc.availFixedActionCodes()
		if err != nil || len(actionCodes) == 0 {
			c.JSON(http.StatusNotFound, response.R{
				StatusCode: http.StatusNotFound,
				Msg:        "找不到可用的固定动作码",
				Data:       nil,
			})
			return
		}

		// response.SuccessRespWithData("操作成功", actionCodes, c)
		response.SuccessRespWithData("操作成功", actionCodes, c)
		return
	}
}

func (tc *TaskController) taskList(req *svcV2.JobListQuery) (taskList []svcV2.DetailedJob, err error) {
	req.PostInit()

	taskList, err = tc.taskSvc.GetJobsByPage(req)
	if err != nil {
		return []svcV2.DetailedJob{}, err
	}
	return taskList, nil
}
func (tc *TaskController) GetTaskListForGin() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req svcV2.JobListQuery
		if err := c.ShouldBindQuery(&req); err != nil {
			response.BadReqResp(c)
			return
		}
		/*
			type JobListQuery struct {
				// PageNum 页码; 可选, 后端会初始化为1 (索引从1开始)
				PageNum int `form:"page_num" json:"page_num" binding:"omitempty"`
				// PageSize 每页数量; 可选, 后端会初始化为20
				PageSize int `form:"page_size" json:"page_size" binding:"omitempty"`
			}

			interface JobListQuery {
				page_num?: number
				page_size?: number
			}
		*/
		taskList, err := tc.taskList(&req)
		if err != nil {
			if errors.Is(err, ErrTaskNotFound) {
				c.JSON(http.StatusNotFound, response.R{
					StatusCode: http.StatusNotFound,
					Msg:        "找不到符合要求的任务列表内容",
					Data:       nil,
				})
				return
			}
			response.DBErrorResp("数据库查询异常", c)
			return
		}

		response.SuccessRespWithData("操作成功", taskList, c)
		return
	}
}

type streamReq struct {
	DoneJobsFetchSize      int `form:"done_tasks_size" binding:"omitempty"`
	CancelledJobsFetchSize int `form:"cancelled_tasks_size" binding:"omitempty"`
}

func (req *streamReq) PostInit() {
	if req.DoneJobsFetchSize <= 0 {
		req.DoneJobsFetchSize = 20
	}
	if req.CancelledJobsFetchSize <= 0 {
		req.CancelledJobsFetchSize = 20
	}
}

func (tc *TaskController) resultStream(req *streamReq, c *gin.Context) {
	req.PostInit()

	_, ok := sse_resp.SetSSEHeaders(c)
	if !ok {
		response.ServiceErrorResp("SSE服务异常", c)
		return
	}

	// 初始化并注册客户端
	client := hubV2.NewTaskClient("", 0)
	sse_resp.SSEInit(c, "正在注册扇出客户端")
	c.Writer.Flush()

	switch {
	case client == nil:
		response.ServiceErrorResp("客户端实例初始化失败", c)
		return
	case tc.taskPusher == nil:
		response.ServiceErrorResp("任务结果推送服务实例初始化失败", c)
		return
	case tc.taskPusher.C == nil:
		response.ServiceErrorResp("任务结果推送接收端缓存初始化失败", c)
		return
	}

	// 注册客户端
	select {
	case tc.taskPusher.Register <- client:
		sse_resp.SSEInit(c, "已注册扇出客户端")
		c.Writer.Flush()
	default:
		sse_resp.SSEError(c, "客户端注册通道已满, 无法为当前会话注册接收端")
		return
	}

	// 推送历史任务
	isRetry := c.GetHeader("X-SSE-Retry") == "true"
	if !isRetry {
		sse_resp.SSEInit(c, "准备推送(等待运行的、正在运行的和已完成的)历史任务列表")
		tasks, err := tc.taskSvc.GetUndoneAndDoneJobs(req.DoneJobsFetchSize)
		if err != nil {
			sse_resp.SSEHistory(c, nil)
		}
		sse_resp.SSEHistory(c, tasks)
		sse_resp.SSEInit(c, "准备推送(被取消的和异常退出的)历史任务列表")
		tasks, err = tc.taskSvc.GetCancelledJobs(req.CancelledJobsFetchSize)
		if err != nil {
			sse_resp.SSEHistory(c, nil)
		}
		sse_resp.SSEHistory(c, tasks)
	}

	// 实时推送
	sse_resp.SSEInit(c, "开始实时推送任务信息(单条)")
	c.Writer.Flush()

	ticker := time.NewTicker(time.Second) // 这个就当作心跳检测了
	defer ticker.Stop()

	for {
		select {
		case <-c.Request.Context().Done():
			tc.taskPusher.Unregister <- client
			sse_resp.SSEDone(c, "已断开连接并注销客户端")
			return
		case <-ticker.C:
			sse_resp.SSEDate(c, time.Now())
		case result := <-client.Chan:
			sse_resp.SSERealtime(c, result)
		}
	}
}

func (tc *TaskController) ResultStreamForGin() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req streamReq
		/*
			type streamReq struct {
				DoneJobsFetchSize      int `form:"done_tasks_size" binding:"omitempty"`
				CancelledJobsFetchSize int `form:"cancelled_tasks_size" binding:"omitempty"`
			}

			interface streamReq {
				done_tasks_size?: number
				cancelled_tasks_size?: number
			}
		*/
		if err := c.ShouldBindQuery(&req); err != nil {
			response.BadReqResp(c)
			return
		}

		tc.resultStream(&req, c)
		return
	}
}
