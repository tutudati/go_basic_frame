package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger 日志管理器
type Logger struct {
	zapLogger *zap.Logger
	level     zapcore.Level
	config    *Config
}

// Config 日志配置
type Config struct {
	Level      string `mapstructure:"level"`
	FilePath   string `mapstructure:"file_path"`
	MaxSize    int    `mapstructure:"max_size"`    // 单个文件最大大小（MB）
	MaxAge     int    `mapstructure:"max_age"`     // 文件保留天数
	MaxBackups int    `mapstructure:"max_backups"` // 最大备份数量
	Compress   bool   `mapstructure:"compress"`    // 是否压缩
}

var (
	defaultLogger *Logger
	logLevels     = map[string]zapcore.Level{
		"debug":  zapcore.DebugLevel,
		"info":   zapcore.InfoLevel,
		"warn":   zapcore.WarnLevel,
		"error":  zapcore.ErrorLevel,
		"dpanic": zapcore.DPanicLevel,
		"panic":  zapcore.PanicLevel,
		"fatal":  zapcore.FatalLevel,
	}
)

// Init 初始化日志管理器
func Init(config *Config) error {
	logger, err := NewLogger(config)
	if err != nil {
		return err
	}
	defaultLogger = logger
	return nil
}

// NewLogger 创建新的日志管理器
func NewLogger(config *Config) (*Logger, error) {
	if config == nil {
		config = &Config{
			Level:      "info",
			FilePath:   "./logs/app.log",
			MaxSize:    100,
			MaxAge:     30,
			MaxBackups: 10,
			Compress:   false,
		}
	}

	// 确保日志目录存在
	logDir := filepath.Dir(config.FilePath)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("创建日志目录失败: %w", err)
	}

	// 设置日志级别
	level, exists := logLevels[strings.ToLower(config.Level)]
	if !exists {
		level = zapcore.InfoLevel
	}

	// 创建编码器配置
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05.000"),
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// 创建核心
	core, err := createCore(config.FilePath, level, encoderConfig)
	if err != nil {
		return nil, err
	}

	// 创建Logger
	logger := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))

	return &Logger{
		zapLogger: logger,
		level:     level,
		config:    config,
	}, nil
}

// createCore 创建日志核心，支持按天分割
func createCore(filePath string, level zapcore.Level, encoderConfig zapcore.EncoderConfig) (zapcore.Core, error) {
	// 创建编码器
	encoder := zapcore.NewJSONEncoder(encoderConfig)

	// 创建文件写入器（按天分割）
	writer := NewDailyRotatingWriter(filePath)

	// 创建核心
	core := zapcore.NewCore(
		encoder,
		zapcore.AddSync(writer),
		level,
	)

	// 添加控制台输出（开发环境使用）
	consoleEncoder := zapcore.NewConsoleEncoder(encoderConfig)
	consoleWriter := zapcore.Lock(os.Stdout)
	consoleCore := zapcore.NewCore(
		consoleEncoder,
		consoleWriter,
		level,
	)

	// 合并核心
	return zapcore.NewTee(core, consoleCore), nil
}

// DailyRotatingWriter 按天分割的日志写入器
type DailyRotatingWriter struct {
	basePath string
	currentFile string
	currentDate string
	file *os.File
}

// NewDailyRotatingWriter 创建按天分割的日志写入器
func NewDailyRotatingWriter(basePath string) *DailyRotatingWriter {
	return &DailyRotatingWriter{
		basePath: basePath,
	}
}

// Write 写入日志
func (w *DailyRotatingWriter) Write(p []byte) (n int, err error) {
	today := time.Now().Format("2006-01-02")
	
	// 检查是否需要切换文件
	if w.currentDate != today || w.file == nil {
		if err := w.rotate(today); err != nil {
			return 0, err
		}
	}
	
	return w.file.Write(p)
}

// rotate 切换日志文件
func (w *DailyRotatingWriter) rotate(date string) error {
	// 关闭现有文件
	if w.file != nil {
		w.file.Close()
	}
	
	// 创建新文件名
	ext := filepath.Ext(w.basePath)
	name := strings.TrimSuffix(w.basePath, ext)
	newFile := fmt.Sprintf("%s.%s%s", name, date, ext)
	
	// 打开新文件
	file, err := os.OpenFile(newFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("打开日志文件失败: %w", err)
	}
	
	w.file = file
	w.currentFile = newFile
	w.currentDate = date
	return nil
}

// Close 关闭日志文件
func (w *DailyRotatingWriter) Close() error {
	if w.file != nil {
		return w.file.Close()
	}
	return nil
}

// GetLogger 获取日志管理器实例
func GetLogger() *Logger {
	return defaultLogger
}

// Debug 调试日志
func Debug(msg string, fields ...zap.Field) {
	if defaultLogger != nil {
		defaultLogger.zapLogger.Debug(msg, fields...)
	}
}

// Info 信息日志
func Info(msg string, fields ...zap.Field) {
	if defaultLogger != nil {
		defaultLogger.zapLogger.Info(msg, fields...)
	}
}

// Warn 警告日志
func Warn(msg string, fields ...zap.Field) {
	if defaultLogger != nil {
		defaultLogger.zapLogger.Warn(msg, fields...)
	}
}

// Error 错误日志
func Error(msg string, fields ...zap.Field) {
	if defaultLogger != nil {
		defaultLogger.zapLogger.Error(msg, fields...)
	}
}

// Panic 恐慌日志
func Panic(msg string, fields ...zap.Field) {
	if defaultLogger != nil {
		defaultLogger.zapLogger.Panic(msg, fields...)
	}
}

// Fatal 致命错误日志
func Fatal(msg string, fields ...zap.Field) {
	if defaultLogger != nil {
		defaultLogger.zapLogger.Fatal(msg, fields...)
	}
}

// Sync 同步日志到磁盘
func Sync() error {
	if defaultLogger != nil {
		return defaultLogger.zapLogger.Sync()
	}
	return nil
}