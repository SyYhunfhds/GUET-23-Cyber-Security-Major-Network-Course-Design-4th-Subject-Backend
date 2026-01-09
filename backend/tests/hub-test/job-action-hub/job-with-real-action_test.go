package job_action_hub

import (
	"backend/entity/models"
	hubV2 "backend/hubs/v2"
	stdmib "backend/mibs/standard-mib"
	"log"
	"math/rand/v2"
	"sync"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var db, _ = gorm.Open(sqlite.Open("main.db"), &gorm.Config{
	Logger: logger.Default.LogMode(logger.Silent),
})
var dbMigrateOnce = sync.Once{}

var monitorManager *hubV2.MonitorManager

var kaliAgentId uint = 14

var taskPusher *hubV2.TaskResultPusherHub

func TestMigrate(t *testing.T) {
	dbMigrateOnce.Do(func() {
		err := db.AutoMigrate(
			&models.Job{},
			&models.MetricLogV2{},
			&models.Agent{},
		)
		if err != nil {
			panic("数据库模型自动迁移失败")
		}
		log.Printf("数据库迁移完成")
	})
}

func TestInitMonitorManager(t *testing.T) {
	monitorManager = hubV2.NewMonitorManager(db)

	defer func() {
		if err := recover(); err != nil {
			t.Errorf("panic: %v", err)
		}
	}()
}
func TestInitTaskPusher(t *testing.T) {
	defer func() {
		if err := recover(); err != nil {
			t.Errorf("任务队列扇出管理器初始化失败: %v", err)
		}
	}()

	taskPusher = hubV2.NewTaskResultPusherHub()
	taskPusher.ListenLatestResult()
	taskPusher.RunPusher()
}
func TestGetAMonitor(t *testing.T) {
	_, err := monitorManager.GetOrInitById(kaliAgentId)
	if err != nil {
		t.Errorf("GetAMonitor error: %v", err)
	}
	// t.Logf("GetAMonitor result: %v", monitor)
}

// 测试在缓存器为空时能否正常报错
func TestRandomJob(t *testing.T) {
	priSize := 1
	secSize := 1
	workerSize := 4

	jobHub := hubV2.NewJobHub(priSize, secSize, workerSize, db, nil)
	jobHub.Init()
	jobHub.StartPool()
	go jobHub.Listen()
	defer jobHub.Shutdown()

	for i := 0; i < (priSize+secSize)*2; i++ {
		newJob := hubV2.DefaultJob(nil)
		newJob.AgentId = rand.UintN(10000)
		newJob.ActionCode = []string{
			hubV2.KSimpleInventoryDetect,
		}
		newJob.SpecializedAction = ""
		newJob.OIDs = []string{stdmib.SysName, stdmib.SysDescr, stdmib.SysContact}

		_ = jobHub.Push(newJob)
		time.Sleep(time.Millisecond * 1000)
		log.Printf("任务运行结果为: %#v", newJob.Result)

		for code, err := range newJob.Result.Errors {
			log.Printf("任务运行错误为: %s: %s", code, err)
			if code == "job_err" {
				log.Printf("成功触发错误: %s : %s", code, err)
				goto EndTest
			}
		}

	}
	t.Errorf("未能触发预定异常: %v", hubV2.ErrNilMonitorCache)

EndTest:
}

// 测试在缓存器不为空时能否正常完成任务

func TestValidJobWithValidCache(t *testing.T) {
	priSize := 1
	secSize := 1
	workerSize := 4

	jobHub := hubV2.NewJobHub(priSize, secSize, workerSize, db, monitorManager)
	jobHub.Init()
	jobHub.StartPool()
	go jobHub.Listen()
	defer jobHub.Shutdown()

	for i := 0; i < (priSize+secSize)*2; i++ {
		newJob := hubV2.DefaultJob(nil)
		newJob.AgentId = kaliAgentId
		newJob.ActionCode = []string{
			hubV2.KSimpleInventoryDetect,
		}
		newJob.SpecializedAction = ""
		newJob.OIDs = []string{stdmib.SysName, stdmib.SysDescr, stdmib.SysContact}

		_ = jobHub.Push(newJob)
		time.Sleep(time.Millisecond * 50)
		log.Printf("任务运行结果为: %#v", newJob.Result)

		for code, err := range newJob.Result.Errors {
			if err != "" {
				// log.Printf("任务运行错误为: %s: %s", code, err)
				t.Errorf("任务运行错误: %s: %s", code, err)
			}
		}

	}
}

// 测试在缓存器不为空且通道开启的情况下能否完成任务
func TestValidJobWithValidChan(t *testing.T) {
	priSize := 1
	secSize := 1
	workerSize := 4

	jobHub := hubV2.NewJobHub(priSize, secSize, workerSize, db, monitorManager)
	jobHub.Init()
	jobHub.StartPool()
	go jobHub.Listen()
	defer jobHub.Shutdown()

	for i := 0; i < (priSize+secSize)*2; i++ {
		newJob := hubV2.DefaultJob(nil)
		newJob.AgentId = kaliAgentId
		newJob.ActionCode = []string{
			hubV2.KSimpleInventoryDetect,
		}
		newJob.SpecializedAction = ""
		newJob.OIDs = []string{stdmib.SysName, stdmib.SysDescr, stdmib.SysContact}
		newJob.ResultChan = taskPusher.ResultChan // 记得切换通道

		_ = jobHub.Push(newJob)
		time.Sleep(time.Millisecond * 50)
		// log.Printf("任务运行结果为: %#v", newJob.Result)

		for code, err := range newJob.Result.Errors {
			if err != "" {
				// log.Printf("任务运行错误为: %s: %s", code, err)
				t.Errorf("任务运行错误: %s: %s", code, err)
			}
		}

	}
	defer taskPusher.Stop()
}
