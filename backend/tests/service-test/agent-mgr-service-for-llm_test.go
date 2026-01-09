package service_test

import (
	"backend/entity/models"
	"backend/services/v2/forLLM"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var db, _ = gorm.Open(sqlite.Open("main.db"), &gorm.Config{
	Logger: logger.Default.LogMode(logger.Silent),
})
var dbMigrateOnce = sync.Once{}

var agentMgr *forLLM.AgentMgrService
var agentMgrInitOnce = sync.Once{}

var kaliAgentId uint = 14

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
func TestAgentMgrInit(t *testing.T) {
	if db == nil {
		t.Errorf("数据库实例未初始化")
		return
	}

	agentMgrInitOnce.Do(func() {
		agentMgr = forLLM.NewAgentMgrService(db)
	})
	log.Printf("已初始化AgentMgrService")
}

func TestGetAgentList(t *testing.T) {
	agents, err := agentMgr.GetAgentList()
	if err != nil {
		t.Errorf("获取Agent列表失败: %v", err)
		return
	}
	log.Printf("Agent列表: ")
	jsonDump, _ := json.Marshal(agents)
	jsonStr := string(jsonDump)
	fmt.Printf("%s\n", jsonStr)
}
