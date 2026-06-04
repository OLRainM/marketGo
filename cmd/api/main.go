package main

import (
	"fmt"
	"os"
	"path/filepath"

	"olraingin.com/mall-backend/internal/config"

	"github.com/natefinch/lumberjack"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	// 1. 加载配置文件
	configPath := getConfigPath()
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		panic(fmt.Sprintf("加载配置文件失败: %v", err))
	}

	// 2. 初始化日志系统
	logger := initLogger(cfg)
	defer logger.Sync()

	// 替换全局logger
	zap.ReplaceGlobals(logger)

	// 3. 打印启动信息
	logger.Info("电脑商城管理系统启动中...",
		zap.String("mode", cfg.Server.Mode),
		zap.Int("port", cfg.Server.Port),
	)

	// 4. TODO: 初始化数据库连接（下一步实现）
	// db := initMySQL(cfg)
	// defer db.Close()

	// 5. TODO: 初始化Redis连接（下一步实现）
	// rdb := initRedis(cfg)
	// defer rdb.Close()

	// 6. TODO: 初始化Gin路由（下一步实现）
	// router := initRouter(cfg, logger, db, rdb)

	// 7. TODO: 启动HTTP服务器
	// addr := fmt.Sprintf(":%d", cfg.Server.Port)
	// logger.Info("服务器启动成功", zap.String("addr", addr))
	// if err := router.Run(addr); err != nil {
	// 	logger.Fatal("服务器启动失败", zap.Error(err))
	// }

	logger.Info("配置加载成功，日志系统初始化完成")
	logger.Info("项目骨架搭建完成，等待后续功能实现...")
}

// getConfigPath 获取配置文件路径
func getConfigPath() string {
	// 优先从环境变量读取
	if configPath := os.Getenv("CONFIG_PATH"); configPath != "" {
		return configPath
	}

	// 默认使用项目根目录下的config/config.yaml
	return "config/config.yaml"
}

// initLogger 初始化Zap日志系统
func initLogger(cfg *config.Config) *zap.Logger {
	// 设置日志级别
	var level zapcore.Level
	switch cfg.Log.Level {
	case "debug":
		level = zapcore.DebugLevel
	case "info":
		level = zapcore.InfoLevel
	case "warn":
		level = zapcore.WarnLevel
	case "error":
		level = zapcore.ErrorLevel
	default:
		level = zapcore.InfoLevel
	}

	// 确保日志目录存在
	logDir := filepath.Dir(cfg.Log.Filename)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		panic(fmt.Sprintf("创建日志目录失败: %v", err))
	}

	// 配置日志切割
	writer := &lumberjack.Logger{
		Filename:   cfg.Log.Filename,
		MaxSize:    cfg.Log.MaxSize,
		MaxBackups: cfg.Log.MaxBackups,
		MaxAge:     cfg.Log.MaxAge,
		Compress:   cfg.Log.Compress,
		LocalTime:  true,
	}

	// 编码器配置
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// 创建Core
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.NewMultiWriteSyncer(zapcore.AddSync(writer), zapcore.AddSync(os.Stdout)),
		level,
	)

	// 创建Logger
	logger := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))

	return logger
}
