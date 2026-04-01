package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"super_admin/internal/platform/logging"
)

// AccessLogger 生成请求级 logger，并在请求结束后输出访问日志。
func AccessLogger(base *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		requestLogger := base.With(
			zap.String("request_id", c.GetString(requestIDKey)),
			zap.String("trace_id", c.GetString(traceIDKey)),
			zap.String("span_id", c.GetString(spanIDKey)),
			zap.String("env", c.GetString(envKey)),
			zap.String("service_name", c.GetString(serviceNameKey)),
			zap.String("method", c.Request.Method),
			zap.String("request_path", c.Request.URL.Path),
		)
		logging.WithContext(c, requestLogger)

		c.Next()

		requestLogger.Info(
			"http access",
			zap.String("route_path", c.FullPath()),
			zap.Int("status", c.Writer.Status()),
			zap.Int64("latency_ms", time.Since(start).Milliseconds()),
			zap.String("client_ip", c.ClientIP()),
		)
	}
}
