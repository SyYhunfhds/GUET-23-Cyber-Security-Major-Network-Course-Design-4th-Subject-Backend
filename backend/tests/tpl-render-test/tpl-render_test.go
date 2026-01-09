package tpl_render_test

import (
	"backend/entity/models"
	hubV2 "backend/hubs/v2"
	svcV2 "backend/services/v2"
	"backend/services/v2/forLLM"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"testing"

	"github.com/flosch/pongo2/v6"
	"github.com/glebarez/sqlite"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const taskCreateTplV0Filepath = "templates/tpl-task-create-v0.md"
const taskCreateTplV1Filepath = "templates/tpl-task-create-v1.md"
const taskCreateTplV2Filepath = "templates/tpl-task-create-v2.md"
const taskCreateTplV3Filepath = "templates/tpl-task-create-v3.md"

var taskCreateV0Tpl = pongo2.Must(pongo2.FromFile(taskCreateTplV0Filepath))
var taskCreateV1Tpl = pongo2.Must(pongo2.FromFile(taskCreateTplV1Filepath))
var taskCreateV2Tpl = pongo2.Must(pongo2.FromFile(taskCreateTplV2Filepath))
var taskCreateV3Tpl = pongo2.Must(pongo2.FromFile(taskCreateTplV3Filepath))

func _TestLoadTpl(t *testing.T) {
	renderedTpl, err := taskCreateV0Tpl.Execute(pongo2.Context{})
	if err != nil {
		t.Error(err)
		return
	}
	fmt.Printf("%s", renderedTpl)
}

// 初始化数据库实例
var db, _ = gorm.Open(sqlite.Open("main.db"), &gorm.Config{
	Logger: logger.Default.LogMode(logger.Silent),
})
var dbMigrateOnce = sync.Once{}

var agentMgrService = forLLM.NewAgentMgrService(db)

func TestMigrate(t *testing.T) {
	dbMigrateOnce.Do(func() {
		err := db.AutoMigrate(
			&models.Job{},
			&models.MetricLogV2{},
			&models.Agent{},
			&models.Message{},
		)
		if err != nil {
			panic("数据库模型自动迁移失败")
		}
		log.Printf("数据库迁移完成")
	})
}

func TestTaskCreateRenderV1(t *testing.T) {
	agents, err := agentMgrService.GetAgentList()
	if err != nil {
		t.Errorf("资产列表获取失败: %v", err.Error())
		return
	}

	jsonBytes, err := json.Marshal(agents)
	if err != nil {
		t.Error(err)
		return
	}
	renderedTpl, err := taskCreateV1Tpl.Execute(pongo2.Context{
		"agents": string(jsonBytes),
	})

	fmt.Printf("%s\n", renderedTpl)
}

// 需要在这边再组装一个Controller出来
type TaskController struct {
	log *zap.SugaredLogger

	taskHub    *hubV2.JobHub
	taskPusher *hubV2.TaskResultPusherHub
	taskSvc    *svcV2.JobService
}

var tc = &TaskController{
	log:        zap.S(),
	taskHub:    hubV2.DefaultJobHub(), // 我们只需要获取到动作就行
	taskPusher: nil,
	taskSvc:    nil,
}

func TestTaskCreateRenderV2(t *testing.T) {
	agents, err := agentMgrService.GetAgentList()
	if err != nil {
		t.Errorf("资产列表获取失败: %v", err.Error())
		return
	}

	jsonBytes, err := json.Marshal(agents)
	if err != nil {
		t.Errorf("资产列表JSON序列化失败: %v", err.Error())
		return
	}

	tc.taskHub.Executor = hubV2.NewJobHubExecutor(nil)
	fixedActions := tc.taskHub.Executor.AvailFixedCodes
	fmt.Printf("固定动作为: %+v\n", fixedActions)

	renderedTpl, err := taskCreateV2Tpl.Execute(pongo2.Context{
		"agents":        string(jsonBytes),
		"fixed_actions": fixedActions,
	})
	fmt.Printf("%s\n", renderedTpl)
}

func TestTaskCreateRenderV3(t *testing.T) {
	agents, err := agentMgrService.GetAgentList()
	if err != nil {
		t.Errorf("资产列表获取失败: %v", err.Error())
		return
	}

	jsonBytes, err := json.Marshal(agents)
	if err != nil {
		t.Errorf("资产列表JSON序列化失败: %v", err.Error())
		return
	}

	tc.taskHub.Executor = hubV2.NewJobHubExecutor(nil)
	fixedActions := tc.taskHub.Executor.AvailFixedCodes
	fmt.Printf("固定动作为: %+v\n", fixedActions)

	renderedTpl, err := taskCreateV3Tpl.Execute(pongo2.Context{
		"agents":        string(jsonBytes),
		"fixed_actions": fixedActions,
	})
	fmt.Printf("%s\n", renderedTpl)
}
