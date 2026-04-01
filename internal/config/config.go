package config

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// HTTPConfig 描述 HTTP 服务监听配置。
type HTTPConfig struct {
	// Host 表示 HTTP 服务监听的主机地址。
	Host string `mapstructure:"host"`
	// Port 表示 HTTP 服务监听端口。
	Port int `mapstructure:"port"`
}

// LogConfig 描述结构化日志配置。
type LogConfig struct {
	// Level 表示日志最小输出级别，例如 debug、info、warn、error。
	Level string `mapstructure:"level"`
	// Format 表示日志编码格式，可选 text 或 json。
	Format string `mapstructure:"format"`
	// Outputs 表示日志输出目标列表，例如 stdout、file。
	Outputs []string `mapstructure:"outputs"`
	// LogDir 表示日志文件输出根目录。
	LogDir string `mapstructure:"log_dir"`
	// FileName 表示普通日志文件名。
	FileName string `mapstructure:"file_name"`
	// ErrorFileName 表示错误日志专用文件名。
	ErrorFileName string `mapstructure:"error_file_name"`
	// MaxSize 表示单个滚动日志文件的最大尺寸，单位为 MB。
	MaxSize int `mapstructure:"max_size"`
	// MaxBackups 表示保留的历史日志文件数量上限。
	MaxBackups int `mapstructure:"max_backups"`
	// MaxAge 表示历史日志文件的最大保留天数。
	MaxAge int `mapstructure:"max_age"`
	// Compress 表示是否压缩归档旧日志文件。
	Compress bool `mapstructure:"compress"`
	// LocalTime 表示日志滚动时是否使用本地时间。
	LocalTime bool `mapstructure:"local_time"`
}

// DatabaseConfig 描述数据库连接与连接池配置。
type DatabaseConfig struct {
	// Enabled 表示是否启用数据库连接。
	Enabled bool `mapstructure:"enabled"`
	// Driver 表示数据库驱动名称，例如 postgres、mysql。
	Driver string `mapstructure:"driver"`
	// DSN 表示数据库连接串。
	DSN string `mapstructure:"dsn"`
	// MaxOpenConns 表示连接池允许的最大打开连接数。
	MaxOpenConns int `mapstructure:"max_open_conns"`
	// MaxIdleConns 表示连接池保留的最大空闲连接数。
	MaxIdleConns int `mapstructure:"max_idle_conns"`
	// ConnMaxLifetime 表示单个连接可复用的最长时间。
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
	// PingOnStart 表示服务启动时是否主动执行数据库连通性检查。
	PingOnStart bool `mapstructure:"ping_on_start"`
	// AutoMigrate 表示服务启动时是否自动执行 GORM 自动迁移。
	AutoMigrate bool `mapstructure:"auto_migrate"`
}

// AuthConfig 描述后台账号认证、会话与验证码配置。
type AuthConfig struct {
	// SessionTTL 表示登录成功后会话令牌的有效期。
	SessionTTL time.Duration `mapstructure:"session_ttl"`
	// PasswordResetCodeTTL 表示找回密码验证码有效期。
	PasswordResetCodeTTL time.Duration `mapstructure:"password_reset_code_ttl"`
	// StepUpCodeTTL 表示二次校验验证码有效期。
	StepUpCodeTTL time.Duration `mapstructure:"step_up_code_ttl"`
	// VerifyCodeLength 表示验证码位数。
	VerifyCodeLength int `mapstructure:"verify_code_length"`
	// LoginFailureThreshold 表示连续失败多少次后触发临时锁定。
	LoginFailureThreshold int `mapstructure:"login_failure_threshold"`
	// LoginLockDuration 表示账号被临时锁定的持续时间。
	LoginLockDuration time.Duration `mapstructure:"login_lock_duration"`
	// DebugLogVerifyCode 表示在开发环境是否把验证码打印到日志中便于联调。
	DebugLogVerifyCode bool `mapstructure:"debug_log_verify_code"`
}

// TraceHeaderConfig 描述所有接口统一返回的响应头配置。
type TraceHeaderConfig struct {
	// TraceID 表示透传给前端和网关的链路追踪标识。
	TraceID string `mapstructure:"trace_id"`
	// SpanID 表示当前服务生成的链路分段标识。
	SpanID string `mapstructure:"span_id"`
	// Env 表示当前服务运行环境，例如 prod 或 staging。
	Env string `mapstructure:"env"`
	// ServiceName 表示响应头中返回的服务名称。
	ServiceName string `mapstructure:"service_name"`
}

// Config 描述当前服务启动所需的运行配置。
type Config struct {
	// AppName 表示服务名称，用于日志与健康检查输出。
	AppName string `mapstructure:"app_name"`
	// GinMode 表示 Gin 运行模式，例如 debug 或 release。
	GinMode string `mapstructure:"gin_mode"`
	// HTTP 聚合 HTTP 服务监听相关配置。
	HTTP HTTPConfig `mapstructure:"http"`
	// Log 聚合结构化日志相关配置。
	Log LogConfig `mapstructure:"log"`
	// Database 聚合数据库连接与连接池配置。
	Database DatabaseConfig `mapstructure:"database"`
	// Auth 聚合登录与会话相关配置。
	Auth AuthConfig `mapstructure:"auth"`
	// TraceHeader 聚合统一响应头配置。
	TraceHeader TraceHeaderConfig `mapstructure:"trace_header"`
}

// Load 使用 viper 统一加载默认值、配置文件与环境变量。
func Load() (Config, error) {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./configs")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	setDefaults(v)

	if err := v.ReadInConfig(); err != nil {
		var configFileNotFound viper.ConfigFileNotFoundError
		if !errors.As(err, &configFileNotFound) {
			return Config{}, fmt.Errorf("read config file: %w", err)
		}
	}

	cfg := Config{
		AppName: v.GetString("app_name"),
		GinMode: v.GetString("gin_mode"),
		HTTP: HTTPConfig{
			Host: v.GetString("http.host"),
			Port: v.GetInt("http.port"),
		},
		Log: LogConfig{
			Level:         v.GetString("log.level"),
			Format:        v.GetString("log.format"),
			Outputs:       stringSlice(v, "log.outputs", []string{"stdout"}),
			LogDir:        v.GetString("log.log_dir"),
			FileName:      v.GetString("log.file_name"),
			ErrorFileName: v.GetString("log.error_file_name"),
			MaxSize:       v.GetInt("log.max_size"),
			MaxBackups:    v.GetInt("log.max_backups"),
			MaxAge:        v.GetInt("log.max_age"),
			Compress:      v.GetBool("log.compress"),
			LocalTime:     v.GetBool("log.local_time"),
		},
		Database: DatabaseConfig{
			Enabled:         v.GetBool("database.enabled"),
			Driver:          v.GetString("database.driver"),
			DSN:             v.GetString("database.dsn"),
			MaxOpenConns:    v.GetInt("database.max_open_conns"),
			MaxIdleConns:    v.GetInt("database.max_idle_conns"),
			ConnMaxLifetime: v.GetDuration("database.conn_max_lifetime"),
			PingOnStart:     v.GetBool("database.ping_on_start"),
			AutoMigrate:     v.GetBool("database.auto_migrate"),
		},
		Auth: AuthConfig{
			SessionTTL:            v.GetDuration("auth.session_ttl"),
			PasswordResetCodeTTL:  v.GetDuration("auth.password_reset_code_ttl"),
			StepUpCodeTTL:         v.GetDuration("auth.step_up_code_ttl"),
			VerifyCodeLength:      v.GetInt("auth.verify_code_length"),
			LoginFailureThreshold: v.GetInt("auth.login_failure_threshold"),
			LoginLockDuration:     v.GetDuration("auth.login_lock_duration"),
			DebugLogVerifyCode:    v.GetBool("auth.debug_log_verify_code"),
		},
		TraceHeader: TraceHeaderConfig{
			TraceID:     v.GetString("trace_header.trace_id"),
			SpanID:      v.GetString("trace_header.span_id"),
			Env:         v.GetString("trace_header.env"),
			ServiceName: v.GetString("trace_header.service_name"),
		},
	}

	return cfg, nil
}

// Address 统一拼接监听地址，避免在入口层重复格式化。
func (c Config) Address() string {
	return fmt.Sprintf("%s:%d", c.HTTP.Host, c.HTTP.Port)
}

// setDefaults 注册服务配置的默认值。
func setDefaults(v *viper.Viper) {
	v.SetDefault("app_name", "operator-portal")
	v.SetDefault("gin_mode", "debug")
	v.SetDefault("http.host", "0.0.0.0")
	v.SetDefault("http.port", 8080)
	v.SetDefault("database.enabled", false)
	v.SetDefault("database.ping_on_start", true)
	v.SetDefault("database.auto_migrate", true)
	v.SetDefault("auth.session_ttl", "12h")
	v.SetDefault("auth.password_reset_code_ttl", "5m")
	v.SetDefault("auth.step_up_code_ttl", "5m")
	v.SetDefault("auth.verify_code_length", 6)
	v.SetDefault("auth.login_failure_threshold", 5)
	v.SetDefault("auth.login_lock_duration", "15m")
	v.SetDefault("auth.debug_log_verify_code", true)
	v.SetDefault("trace_header.trace_id", "abc123456789def09876")
	v.SetDefault("trace_header.span_id", "gateway-span-001")
	v.SetDefault("trace_header.env", "prod")
	v.SetDefault("trace_header.service_name", "gateway")
}

// stringSlice 统一解析字符串数组配置，并兼容逗号分隔的环境变量。
func stringSlice(v *viper.Viper, key string, fallback []string) []string {
	values := v.GetStringSlice(key)
	if len(values) > 0 {
		return values
	}

	raw := strings.TrimSpace(v.GetString(key))
	if raw == "" {
		return fallback
	}

	parts := strings.Split(raw, ",")
	results := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			results = append(results, trimmed)
		}
	}

	if len(results) == 0 {
		return fallback
	}

	return results
}
