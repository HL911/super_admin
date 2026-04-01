package middleware

import (
	"github.com/gin-gonic/gin"

	"super_admin/internal/config"
)

const (
	// traceIDKey 表示链路追踪标识在上下文中的键名。
	traceIDKey = "trace_id"
	// spanIDKey 表示当前链路分段标识在上下文中的键名。
	spanIDKey = "span_id"
	// envKey 表示部署环境在上下文中的键名。
	envKey = "env"
	// serviceNameKey 表示服务名在上下文中的键名。
	serviceNameKey = "service_name"
)

// TraceHeaders 为所有响应统一注入链路与环境标识头。
func TraceHeaders(cfg config.TraceHeaderConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(traceIDKey, cfg.TraceID)
		c.Set(spanIDKey, cfg.SpanID)
		c.Set(envKey, cfg.Env)
		c.Set(serviceNameKey, cfg.ServiceName)

		c.Header("X-Trace-Id", cfg.TraceID)
		c.Header("X-Span-Id", cfg.SpanID)
		c.Header("X-Env", cfg.Env)
		c.Header("X-Service-Name", cfg.ServiceName)
		c.Next()
	}
}
