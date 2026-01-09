package chat_message_service

import (
	"backend/entity/models"
	"backend/services/v2/forLLM"
	"log"
	"sync"
	"testing"

	"github.com/glebarez/sqlite"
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

var svc = forLLM.NewMessageService(db)

func TestGetHistoryMsg(t *testing.T) {
	targetId := "5fe79b2f-8e6b-49a5-a1ff-c63e76191a97"

	var req = forLLM.HistoryMsgReq{
		ChatID: targetId,
	}
	req.PostInit()

	res, err := svc.GetHistoryMessages(&req)
	if err != nil {
		t.Error(err)
	}

	maxLength := 10

	for idx, msg := range res {
		if len(msg.Content) > maxLength {
			log.Printf("[%d] [%v] %s: %s...", idx+1, msg.Timestamp.Format("2006-01-02 15:04:05"), msg.Role, msg.Content[:10])
		} else {
			log.Printf("[%d] [%v] %s: %s", idx+1, msg.Timestamp.Format("2006-01-02 15:04:05"), msg.Role, msg.Content)
		}
	}
}

func TestGetChatList(t *testing.T) {
	var req forLLM.ChatListReq
	req.PostInit()

	res, err := svc.GetChatList(&req)
	if err != nil {
		t.Error(err)
	}
	for idx, chat := range res {
		log.Printf("[%v] [%v] %v", idx+1, chat.ChatID, chat.Title)
	}
}

func TestDeleteChat(t *testing.T) {
	chatID := "4f6e919f-e4b3-4b97-a51c-0b1045785f18"
	if err := svc.DeleteChat(chatID); err != nil {
		t.Error(err)
	}
	log.Printf("删除%v对话成功", chatID)
}
