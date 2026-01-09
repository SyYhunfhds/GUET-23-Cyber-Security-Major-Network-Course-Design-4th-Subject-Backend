package tools

import (
	"backend/core"
	"backend/tools/mq"

	"github.com/tmc/langchaingo/llms/openai"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type AppContext struct {
	Config    *core.Config
	DB        *gorm.DB
	SimpleLog *zap.SugaredLogger
	// LLM LLM实例
	LLM *openai.LLM

	MonitorManager *mq.MonitorManagerCls
}

func NewAppContext() *AppContext {
	conf := core.GetConfig()
	s, _ := InitLogger(conf) // 获取日志记录器

	sqliteDB := initSqliteDB(conf)
	initSqliteModel(sqliteDB)

	monitorManager := mq.NewMonitorManager(sqliteDB)

	//db := initPsqlDB(conf)
	// initSqliteModel(db)

	// redisDB := initRedisDB(conf)

	return &AppContext{
		Config:    conf,
		DB:        sqliteDB,
		SimpleLog: s,
		LLM:       NewLLM(conf),

		MonitorManager: monitorManager,
	}
}

func NewAppContextWithConf(conf *core.Config) *AppContext {
	s, _ := InitLogger(conf) // 获取日志记录器

	sqliteDB := initSqliteDB(conf)
	initSqliteModel(sqliteDB)

	monitorManager := mq.NewMonitorManager(sqliteDB)

	//db := initPsqlDB(conf)
	// initSqliteModel(db)

	// redisDB := initRedisDB(conf)

	return &AppContext{
		Config:    conf,
		DB:        sqliteDB,
		SimpleLog: s,

		MonitorManager: monitorManager,
	}
}
