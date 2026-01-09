package tools

import (
	"backend/core"
	"backend/entity/models"
	"path/filepath"
	"reflect"
	"strings"
	"unicode"

	// "ems/m/ems/internal/models"
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/glebarez/sqlite"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var SqliteDB *gorm.DB

var PsqlDB *gorm.DB
var RedisDB *redis.Client

func SnakeCase2underlineCase(in string) (out string) {
	outStringBuilder := strings.Builder{}
	outStringBuilder.WriteRune('_') // 前导下划线

	for index, r := range in {
		if unicode.IsUpper(r) {
			if index != 0 {
				outStringBuilder.WriteRune('_')
			}
			outStringBuilder.WriteRune(unicode.ToLower(r))
		} else {
			outStringBuilder.WriteRune(r)
		}
	}
	out = outStringBuilder.String()
	// fmt.Printf("Sqlite数据库URL连接参数键序列化为:%#v\n", out)
	return out
}

func initSqliteDB(config *core.Config) *gorm.DB {
	if SqliteDB != nil {
		return SqliteDB
	}

	sqliteConf := config.SqliteDB
	projectPath := filepath.Join(config.Server.Root, sqliteConf.DB.File)[2:] // 不知道为什么会多出个./在前面
	if err := os.MkdirAll(
		filepath.Dir(projectPath), os.ModePerm,
	); err != nil {
		panic(fmt.Sprintf("无法创建sqlite数据库目录: %v", err))
	}

	urlParams := strings.Builder{}

	v := reflect.ValueOf(sqliteConf.DBURLParams)
	t := reflect.TypeOf(sqliteConf.DBURLParams)

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldName := t.Field(i).Name
		// fieldType := t.Field(i).Type
		fieldName = SnakeCase2underlineCase(fieldName)
		fieldValue := field.Interface()

		urlParams.WriteString(fieldName + "=" + fmt.Sprintf("%v", fieldValue) + "&")
	}
	// fmt.Printf("SQLite数据库连接字符串为%#v\n", urlParams.String())

	SqliteDB, err := gorm.Open(sqlite.Open(sqliteConf.DB.File+"?"+urlParams.String()), &gorm.Config{
		// Logger:                 logger.Default.LogMode(logger.Info),
		Logger:                 logger.Default.LogMode(logger.Silent),
		DryRun:                 sqliteConf.DBConfigParams.DryRun,
		SkipDefaultTransaction: sqliteConf.DBConfigParams.SkipDefaultTransaction,
		PrepareStmt:            sqliteConf.DBConfigParams.PrepareStmt,
		DisableAutomaticPing:   sqliteConf.DBConfigParams.DisableAutomaticPing,
	})
	if err != nil {
		panic("SQLite数据库连接失败")
	}

	log.Printf("Sqlite数据库连接成功\n")
	return SqliteDB
}

var initSqliteModelOnce sync.Once

func initSqliteModel(PsqlDB *gorm.DB) {
	initSqliteModelOnce.Do(func() {
		// 创建表结构
		if PsqlDB != nil {
			err := PsqlDB.AutoMigrate(
				&models.Auth{}, &models.Profile{},
				&models.Agent{}, &models.MetricLog{},
				&models.MetricLogV2{}, &models.Job{},
				&models.Message{}, // LLM对话历史
			)
			if err != nil {
				panic("Sqlite数据库模型自动迁移失败")
			}
			log.Printf("Sqlite数据库迁移完成")
		} else {
			panic("Sqlite数据库未连接")
		}
	})
}
