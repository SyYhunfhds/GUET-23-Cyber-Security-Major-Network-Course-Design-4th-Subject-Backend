package msg_persistor

import (
	"backend/entity/models"
	hubV2 "backend/hubs/v2"
	"backend/pkg/tokenizer"
	"log"
	"sync"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/tmc/langchaingo/llms"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var db, _ = gorm.Open(sqlite.Open("main.db"), &gorm.Config{
	Logger: logger.Default.LogMode(logger.Info),
})
var dbMigrateOnce = sync.Once{}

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

var persistor *hubV2.LLMChatPersistor

// 固定的用来初始化消息存储器
func TestInit(t *testing.T) {
	persistor = hubV2.NewLLMChatPersistor(db)
	persistor.Start()

	_ = gofakeit.Seed(time.Now().UnixNano())

	defer func() {
		if err := recover(); err != nil {
			t.Errorf("消息持久化管理器初始化失败: %v", err)
		}
	}()
}

// 压测接口
func generateRandomMsg() *hubV2.ChatMessage {
	randomContent := gofakeit.LoremIpsumSentence(1024)

	return &hubV2.ChatMessage{
		ChatID:  uuid.New().String(),
		Content: randomContent,
		Type:    llms.ChatMessageTypeGeneric,
		Token:   tokenizer.GetTokenCount(randomContent),
	}
}

func TestMessagesPressureAttack(t *testing.T) {
	maxCycle := 100
	var totalGenerationCost int64 = 0
	var totalPersistCost int64 = 0
	wg := sync.WaitGroup{}

	quitImmediately := false

	for i := 0; i < maxCycle || quitImmediately; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			start := time.Now().UnixMilli()
			msg := generateRandomMsg()
			end := time.Now().UnixMilli()
			log.Printf("消息生成耗时: %v ms", end-start)
			totalGenerationCost += end - start

			start = time.Now().UnixMicro()
			err := persistor.AtomicPush(msg)
			if err != nil {
				t.Errorf("消息持久化失败: %v, 已存储共%v条消息", err, i+1)
				quitImmediately = true
				return
			}
			end = time.Now().UnixMicro()
			log.Printf("消息持久化耗时: %v us", end-start)
			totalPersistCost += end - start
		}()
	}
	wg.Wait()
	log.Printf("消息生成平均耗时: %v ms", float64(totalGenerationCost)/float64(maxCycle)) // 平均耗时ms
	log.Printf("消息持久化平均耗时: %v us", float64(totalPersistCost)/float64(maxCycle))
}

func TestPesistorShutdown(t *testing.T) {
	log.Printf("尝试关闭消息持久化管理器")
	persistor.Stop()

	defer func() {
		if err := recover(); err != nil {
			t.Errorf("消息持久化管理器资源回收失败: %v", err)
		}
	}()
	log.Printf("消息持久化管理器已关闭")
}
