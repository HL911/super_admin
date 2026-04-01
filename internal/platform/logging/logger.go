package logging

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"

	"super_admin/internal/config"
)

const loggerKey = "logger"

// Log 是全局日志实例，便于兼容参考实现中的调用方式。
var Log *zap.Logger = zap.NewNop()

// New 构造基于 zap 的结构化日志实例，输出风格与参考文件保持一致。
func New(cfg config.LogConfig) (*zap.Logger, error) {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.TimeKey = "timestamp"
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = func(level zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString("[" + strings.ToUpper(level.String()) + "]")
	}

	var encoder zapcore.Encoder
	if strings.EqualFold(cfg.Format, "json") {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	} else {
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	}

	logLevel := parseLevel(cfg.Level)

	writeSyncers, err := buildWriteSyncers(cfg)
	if err != nil {
		return nil, err
	}

	cores := []zapcore.Core{
		zapcore.NewCore(encoder, zapcore.NewMultiWriteSyncer(writeSyncers...), logLevel),
	}

	if hasOutput(cfg.Outputs, "file") {
		errorWriter, err := buildErrorSyncer(cfg)
		if err != nil {
			return nil, err
		}

		errorLevel := zap.LevelEnablerFunc(func(level zapcore.Level) bool {
			return level >= zapcore.ErrorLevel
		})
		cores = append(cores, zapcore.NewCore(encoder, errorWriter, errorLevel))
	}

	logger := zap.New(
		zapcore.NewTee(cores...),
		zap.AddCaller(),
		zap.AddStacktrace(zapcore.PanicLevel),
	)

	return logger, nil
}

// SetGlobal 设置全局 logger，并替换 zap 默认全局实例。
func SetGlobal(logger *zap.Logger) {
	if logger == nil {
		Log = zap.NewNop()
		zap.ReplaceGlobals(Log)
		return
	}

	Log = logger
	zap.ReplaceGlobals(logger)
}

// Sync 同步日志缓冲区。
func Sync() error {
	return Log.Sync()
}

// WithOptions 返回带指定选项的新日志实例。
func WithOptions(opts ...zap.Option) *zap.Logger {
	return Log.WithOptions(opts...)
}

// WithSkip 返回跳过指定调用层级的日志实例。
func WithSkip(skip int) *zap.Logger {
	return Log.WithOptions(zap.AddCallerSkip(skip))
}

// With 返回附带固定字段的新日志实例。
func With(fields ...zap.Field) *zap.Logger {
	return Log.With(fields...)
}

// Debugf 兼容格式化调试日志。
func Debugf(format string, args ...any) {
	WithSkip(1).Debug(fmt.Sprintf(format, args...))
}

// Infof 兼容格式化信息日志。
func Infof(format string, args ...any) {
	WithSkip(1).Info(fmt.Sprintf(format, args...))
}

// Warnf 兼容格式化警告日志。
func Warnf(format string, args ...any) {
	WithSkip(1).Warn(fmt.Sprintf(format, args...))
}

// Errorf 兼容格式化错误日志。
func Errorf(format string, args ...any) {
	WithSkip(1).Error(fmt.Sprintf(format, args...))
}

// Fatalf 兼容格式化致命日志。
func Fatalf(format string, args ...any) {
	WithSkip(1).Fatal(fmt.Sprintf(format, args...))
}

// Panicf 兼容格式化 panic 日志。
func Panicf(format string, args ...any) {
	WithSkip(1).Panic(fmt.Sprintf(format, args...))
}

// Debug 记录调试日志。
func Debug(args ...any) {
	WithSkip(1).Debug(fmt.Sprint(args...))
}

// Info 记录信息日志。
func Info(args ...any) {
	WithSkip(1).Info(fmt.Sprint(args...))
}

// Warn 记录警告日志。
func Warn(args ...any) {
	WithSkip(1).Warn(fmt.Sprint(args...))
}

// Error 记录错误日志。
func Error(args ...any) {
	WithSkip(1).Error(fmt.Sprint(args...))
}

// Fatal 记录致命日志。
func Fatal(args ...any) {
	WithSkip(1).Fatal(fmt.Sprint(args...))
}

// WithContext 把请求级 logger 写入 gin 上下文。
func WithContext(c *gin.Context, logger *zap.Logger) {
	c.Set(loggerKey, logger)
}

// FromContext 从 gin 上下文中读取请求级 logger。
func FromContext(c *gin.Context) *zap.Logger {
	raw, ok := c.Get(loggerKey)
	if !ok {
		return Log
	}

	logger, ok := raw.(*zap.Logger)
	if !ok || logger == nil {
		return Log
	}

	return logger
}

// Context 返回带请求 logger 的标准 context。
func Context(c *gin.Context) context.Context {
	return context.WithValue(c.Request.Context(), loggerKey, FromContext(c))
}

// parseLevel 把配置中的日志级别字符串转换为 zap 级别。
func parseLevel(level string) zapcore.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return zapcore.DebugLevel
	case "warn":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	default:
		return zapcore.InfoLevel
	}
}

// buildWriteSyncers 根据输出配置构造普通日志输出目标。
func buildWriteSyncers(cfg config.LogConfig) ([]zapcore.WriteSyncer, error) {
	outputs := cfg.Outputs
	if len(outputs) == 0 {
		outputs = []string{"stdout"}
	}

	syncers := make([]zapcore.WriteSyncer, 0, len(outputs))
	for _, output := range outputs {
		switch strings.ToLower(strings.TrimSpace(output)) {
		case "stdout":
			syncers = append(syncers, zapcore.AddSync(os.Stdout))
		case "file":
			filePath := filepath.Join(cfg.LogDir, cfg.FileName)
			if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
				return nil, fmt.Errorf("create log dir: %w", err)
			}
			syncers = append(syncers, zapcore.AddSync(&lumberjack.Logger{
				Filename:   filePath,
				MaxSize:    cfg.MaxSize,
				MaxBackups: cfg.MaxBackups,
				MaxAge:     cfg.MaxAge,
				Compress:   cfg.Compress,
				LocalTime:  cfg.LocalTime,
			}))
		default:
			return nil, fmt.Errorf("invalid log output: %s", output)
		}
	}

	if len(syncers) == 0 {
		syncers = append(syncers, zapcore.AddSync(os.Stdout))
	}

	return syncers, nil
}

// buildErrorSyncer 构造错误级别日志专用的滚动文件输出。
func buildErrorSyncer(cfg config.LogConfig) (zapcore.WriteSyncer, error) {
	errorPath := filepath.Join(cfg.LogDir, cfg.ErrorFileName)
	if err := os.MkdirAll(filepath.Dir(errorPath), 0o755); err != nil {
		return nil, fmt.Errorf("create error log dir: %w", err)
	}

	return zapcore.AddSync(&lumberjack.Logger{
		Filename:   errorPath,
		MaxSize:    cfg.MaxSize,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,
		Compress:   cfg.Compress,
		LocalTime:  cfg.LocalTime,
	}), nil
}

// hasOutput 判断当前日志输出配置中是否包含指定目标。
func hasOutput(outputs []string, target string) bool {
	for _, output := range outputs {
		if strings.EqualFold(strings.TrimSpace(output), target) {
			return true
		}
	}

	return false
}
