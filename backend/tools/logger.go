package tools

import (
	"backend/core"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"fmt"
	"os"
)

var SugaredLogger *zap.SugaredLogger
var CompleteLogger *zap.Logger

func InitLogger(conf *core.Config) (
	SimpleLogger *zap.SugaredLogger, Logger *zap.Logger,
) {
	if SugaredLogger != nil && CompleteLogger != nil {
		return SugaredLogger, CompleteLogger
	}
	// 1. 设置日志写入器 (Writer)
	// 同时写入文件和控制台
	println(conf.Server.Root)
	logFile := filepath.Join(
		conf.Server.Root, conf.Log.Filename,
	)[2:] // 默认为./log/server.log
	println(logFile)
	if err := os.MkdirAll(filepath.Dir(logFile), os.ModePerm); err != nil {
		panic(fmt.Sprintf("无法创建日志目录: %v", err))
	}
	fileWriter, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		panic(fmt.Sprintf("无法创建日志写入控制器: %v", err))
	}

	// 使用 MultiWriter 将日志同时输出到文件和标准输出
	// os.Stdout 代表控制台
	multiWriter := zapcore.NewMultiWriteSyncer(zapcore.AddSync(fileWriter), zapcore.AddSync(os.Stdout))

	// 2. 设置日志编码器 (Encoder)
	// 用于定义日志的格式，比如时间格式、日志级别如何显示等
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder   // 使用 ISO8601 格式的时间
	encoderConfig.TimeKey = "time"                          // 时间字段的 Key
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder // 日志级别大写，如 "INFO"
	encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder // 调用者信息，短路径格式

	// 使用 JSON 格式的编码器
	jsonEncoder := zapcore.NewJSONEncoder(encoderConfig)

	// 3. 创建核心(Executor)
	// Executor 需要三样东西：Encoder, WriteSyncer, log Level
	// 这里我们设置日志级别为 InfoLevel，意味着 Info、Warn、Error、Fatal 级别的日志都会被记录
	core := zapcore.NewCore(jsonEncoder, multiWriter, zap.InfoLevel)

	// 4. 创建 CompleteLogger
	// zap.AddCaller() 会在日志中添加调用代码的位置信息 (文件名和行号)
	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))

	// 5. 替换全局 CompleteLogger
	// 通过调用 zap.ReplaceGlobals，之后就可以在任何地方使用 zap.L() 和 zap.S() 获取这个 logger 实例了
	// zap.L返回完整但性能相对较差的日志记录器, zap.S则返回功能精简但性能相对较好的日志记录器
	zap.ReplaceGlobals(logger)
	zap.S().Info("Zap日志控制器初始化完成")

	SugaredLogger = zap.S()
	CompleteLogger = zap.L()

	return SugaredLogger, CompleteLogger
}
