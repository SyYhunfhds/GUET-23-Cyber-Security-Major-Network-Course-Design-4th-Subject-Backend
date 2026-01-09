package job_hub

import (
	"backend/entity/models"
	hubV2 "backend/hubs/v2"
	stdmib "backend/mibs/standard-mib"
	"errors"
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
	Logger: logger.Default.LogMode(logger.Info),
})
var dbMigrateOnce = sync.Once{}

// 串行执行，确保这个能先执行
/*
蜜汁建不了job表
*/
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

/*
由于该测试样例绑定业务逻辑, 因此不得不提升到main包中以获取依赖注入上下文
*/

// 测试启动任务协程池后通道能不能满
func TestBufferFullWhenPoolRunning(t *testing.T) {
	priSize := 1
	secSize := 1
	workerSize := 4

	jobHub := hubV2.NewJobHub(priSize, secSize, workerSize, db, nil)
	jobHub.Init()
	jobHub.StartPool()
	go jobHub.Listen()
	defer jobHub.Shutdown()

	for i := 0; i < (priSize+secSize)*4; i++ {
		if i > 0 {
			time.Sleep(50 * time.Millisecond)
		}

		newJob := hubV2.DefaultJob(nil)
		if err := jobHub.Push(newJob); err != nil {
			if !errors.Is(err, hubV2.ErrJobBufferFull) && i > priSize+secSize {
				t.Errorf("异常%v不为通道满无法存入", err)
			}
			log.Printf("第%v次添加任务时失败: %v", i+1, err)
			continue
		}
		// log.Printf("第%v次添加任务成功", i+1)
	}
	// 在测试代码结尾
	var count int64
	jobHub.Persistor.DB.Model(&hubV2.Job{}).Count(&count)
	log.Printf("测试结束前，数据库中共有 %d 条任务记录", count)
}

// 测试随机Job数据
func generateRandomAction(size int) hubV2.StrArray {
	var actionCode hubV2.StrArray
	for i := 0; i < size; i++ {
		actionCode = append(actionCode, string(rand.Int32()))
	}
	return actionCode
}
func generateRandomOIDs(size int) hubV2.StrArray {
	var oids hubV2.StrArray
	for i := 0; i < size; i++ {
		oids = append(oids, string(rand.Int32()))
	}
	return oids
}

func TestRandomJob(t *testing.T) {
	priSize := 1
	secSize := 1
	workerSize := 4

	jobHub := hubV2.NewJobHub(priSize, secSize, workerSize, db, nil)
	jobHub.Init()
	jobHub.StartPool()
	go jobHub.Listen()
	defer jobHub.Shutdown()

	for i := 0; i < (priSize+secSize)*4; i++ {
		if i > 0 {
			time.Sleep(50 * time.Millisecond)
		}

		newJob := hubV2.DefaultJob(nil)
		newJob.AgentId = rand.UintN(10000)
		newJob.ActionCode = []string{"cpu_stat", "memory_stat", "metric_stat"}
		newJob.SpecializedAction = "WALK"
		newJob.OIDs = []string{stdmib.SysName, stdmib.SysDescr, stdmib.SysContact}

		if err := jobHub.Push(newJob); err != nil {
			if !errors.Is(err, hubV2.ErrJobBufferFull) && i > priSize+secSize {
				t.Errorf("异常%v不为通道满无法存入", err)
			}
			log.Printf("第%v次添加任务时失败: %v", i+1, err)
			continue
		}
		// log.Printf("第%v次添加任务成功", i+1)
	}
	// 在测试代码结尾
	var count int64
	jobHub.Persistor.DB.Model(&hubV2.Job{}).Count(&count)
	log.Printf("测试结束前，数据库中共有 %d 条任务记录", count)
}

// 测试任务超时
func TestJobTimeout(t *testing.T) {
	priSize := 1
	secSize := 1
	workerSize := 4

	jobHub := hubV2.NewJobHub(priSize, secSize, workerSize, db, nil)
	jobHub.Init()
	jobHub.StartPool()
	go jobHub.Listen()
	defer jobHub.Shutdown()

	for i := 0; i < (priSize+secSize)*2; i++ {
		if i > 0 {
			time.Sleep(50 * time.Millisecond)
		}

		newJob := hubV2.DefaultJob(nil)
		newJob.AgentId = rand.UintN(10000)
		newJob.ActionCode = []string{"cpu_stat", "memory_stat", "metric_stat"}
		newJob.SpecializedAction = "WALK"
		newJob.OIDs = []string{stdmib.SysName, stdmib.SysDescr, stdmib.SysContact}
		newJob.Lasting = 4

		if err := jobHub.Push(newJob); err != nil {
			if !errors.Is(err, hubV2.ErrJobBufferFull) && i > priSize+secSize {
				t.Errorf("异常%v不为通道满无法存入", err)
			}
			log.Printf("第%v次添加任务时失败: %v", i+1, err)
			continue
		}
		// log.Printf("第%v次添加任务成功", i+1)
	}
	// 在测试代码结尾
	var count int64
	jobHub.Persistor.DB.Model(&hubV2.Job{}).Count(&count)
	log.Printf("测试结束前，数据库中共有 %d 条任务记录", count)
}

// 用来测试管理器能否消耗未完成的任务的
func _TestOnceCompleteUndoneJobs(t *testing.T) {
	priSize := 1
	secSize := 1
	workerSize := 4

	jobHub := hubV2.NewJobHub(priSize, secSize, workerSize, db, nil)
	jobHub.Init()
	jobHub.StartPool()
	if err := jobHub.PushUndoneJobs(); err != nil {
		t.Errorf("无法将未完成的任务重新加入任务队列: %v", err)
	}
	go jobHub.Listen()
	defer jobHub.Shutdown()

	time.Sleep(30 * time.Second)
}
