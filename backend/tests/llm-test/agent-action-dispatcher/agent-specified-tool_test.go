package agent_action_dispatcher

import (
	"backend/DTO"
	"backend/entity/models"
	monitor_v2 "backend/entity/monitor/v2"
	hubV2 "backend/hubs/v2"
	"backend/pkg/tokenizer"
	"encoding/json"
	"log"
	"sync"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var kaliAgentCfg = &DTO.AgentConfigDTO{
	Target:      "192.168.100.133",
	Port:        161,
	RWCommunity: "SyYhunfhds",
	ROCommunity: "bQgAaIbBdCcY",
	Version:     2,
}
var kaliAgent, _ = monitor_v2.NewLinuxMonitorV2(kaliAgentCfg)

func initAllAgents() {
	_ = kaliAgent.Connect()
}

func getTokenFromObj(res any) int {
	jsonByte, _ := json.Marshal(res)
	jsonStr := string(jsonByte)
	log.Printf("JSON序列化内容: \n%v", jsonStr)

	return tokenizer.GetTokenCount(jsonStr)
}

// 首先需要初始化一下数据库
var db, _ = gorm.Open(sqlite.Open("main.db"), &gorm.Config{
	Logger: logger.Default.LogMode(logger.Silent),
})
var dbMigrateOnce = sync.Once{}

// 串行执行，确保这个能先执行
/*
 */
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

var monitorCache = hubV2.NewMonitorManager(db)

func TestMonitorCacheInit(t *testing.T) {
	if monitorCache == nil {
		t.Error("监控缓存初始化失败")
	}
}

var executor = hubV2.NewAgentExecutor(monitorCache)

func TestDispatcherInit(t *testing.T) {
	if len(executor.AvailFixedCodes) == 0 {
		t.Error("动作分发器初始化失败")
	}
}

func newReqMock(codes []string) *hubV2.ExpandedActionReq {
	return &hubV2.ExpandedActionReq{
		FixedActionReq: hubV2.FixedActionReq{
			AgentId:     14,
			ActionCodes: codes,
		},
	}
}

/*
func TestSimpleInventoryDetect(t *testing.T) {
	req := newReqMock([]string{hubV2.KSimpleInventoryDetect})

	res := executor.Execute(req)
	if len(res.(*hubV2.ActionResult).Errors) > 0 {
		for code, err := range res.(*hubV2.ActionResult).Errors {
			if err == "" {
				continue
			}

			t.Errorf("动作 %s 执行失败: %v", code, err)
		}
	}
	fmt.Printf("基础资产发现结果: %v", res)
}
func TestCoreHealthCheck(t *testing.T) {
	req := newReqMock([]string{hubV2.KCoreHealthCheck})

	res := executor.Execute(req)
	if len(res.(*hubV2.ActionResult).Errors) > 0 {
		for code, err := range res.(*hubV2.ActionResult).Errors {
			if err == "" {
				continue
			}

			t.Errorf("动作 %s 执行失败: %v", code, err)
		}
	}
	fmt.Printf("核心健康自检结果: %v", res)
}
func TestFullSystemSnapshot(t *testing.T) {
	req := newReqMock([]string{hubV2.KFullSystemSnapshot})

	res := executor.Execute(req)
	if len(res.(*hubV2.ActionResult).Errors) > 0 {
		for code, err := range res.(*hubV2.ActionResult).Errors {
			if err == "" {
				continue
			}

			t.Errorf("动作 %s 执行失败: %v", code, err)
		}
	}
	fmt.Printf("全量系统快照结果: %v", res)
}
func TestStorageAndNetworkOverview(t *testing.T) {
	req := newReqMock([]string{hubV2.KStorageAndNetworkOverview})

	res := executor.Execute(req)
	if len(res.(*hubV2.ActionResult).Errors) > 0 {
		for code, err := range res.(*hubV2.ActionResult).Errors {
			if err == "" {
				continue
			}

			t.Errorf("动作 %s 执行失败: %v", code, err)
		}
	}
	fmt.Printf("存储与网络概览结果: %v", res)
}
func TestHeartbeat(t *testing.T) {
	req := newReqMock([]string{hubV2.KHeartbeat})

	res := executor.Execute(req)
	if len(res.(*hubV2.ActionResult).Errors) > 0 {
		for code, err := range res.(*hubV2.ActionResult).Errors {
			if err == "" {
				continue
			}

			t.Errorf("动作 %s 执行失败: %v", code, err)
		}
	}
	fmt.Printf("心跳/连接活性检测结果: %v", res)
}

func TestIfMonitorInvalid(t *testing.T) {
	req := newReqMock([]string{hubV2.KSimpleInventoryDetect})
	req.AgentId = 99999

	res := executor.Execute(req)
	if _, ok := res.(*hubV2.ActionResult); ok {
		for code, err := range res.(*hubV2.ActionResult).Errors {
			if err == "" {
				continue
			}
			log.Printf("动作 %s 执行失败: %v", code, err)
		}
	} else {
		log.Printf("动作执行结果: %v", res)
		return
	}
	t.Errorf("动作执行成功，但AgentId不存在，应该返回错误")
	return
}

*/
