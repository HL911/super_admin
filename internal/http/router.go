package http

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"super_admin/internal/bootstrap"
	"super_admin/internal/http/middleware"
	"super_admin/internal/modules/audit"
	"super_admin/internal/modules/auth"
	authservice "super_admin/internal/modules/auth/service"
	"super_admin/internal/modules/fleet"
	"super_admin/internal/modules/i18n"
	"super_admin/internal/modules/iam"
	"super_admin/internal/modules/lobster"
	"super_admin/internal/modules/observability"
	"super_admin/internal/modules/overview"
	"super_admin/internal/modules/platform"
	"super_admin/internal/modules/privacy"
	"super_admin/internal/modules/resilience"
	"super_admin/internal/modules/risk"
	"super_admin/internal/modules/tickets"
	"super_admin/internal/platform/database"
	"super_admin/internal/platform/response"
	"super_admin/internal/platform/timefmt"
)

// NewRouter 负责装配全局中间件、基础探针和所有业务模块路由。
func NewRouter(app *bootstrap.App) *gin.Engine {
	gin.SetMode(app.Config.GinMode)
	authService := authservice.New(app.DB, app.Logger, app.Config.Auth)

	router := gin.New()
	// 默认不信任任何代理，避免 ClientIP 被伪造的代理头污染。
	if err := router.SetTrustedProxies(nil); err != nil {
		app.Logger.Warn("set trusted proxies failed", zap.Error(err))
	}
	router.Use(gin.Recovery())
	router.Use(middleware.RequestID())
	router.Use(middleware.TraceHeaders(app.Config.TraceHeader))
	router.Use(middleware.AccessLogger(app.Logger))

	// healthz 主要服务于容器探针和基础存活检测。
	router.GET("/healthz", func(c *gin.Context) {
		// 设置健康检查超时上下文，避免长时间阻塞
		healthCtx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		// 返回服务健康状态信息
		response.OK(c, gin.H{
			"service":  app.Config.AppName,                 // 服务名称
			"status":   "ok",                               // 服务状态
			"time":     timefmt.Now(),                      // 当前时间
			"database": database.Health(healthCtx, app.DB), // 数据库连接状态
		})
	})

	api := router.Group("/api/v1")
	api.GET("/ping", func(c *gin.Context) {
		response.OK(c, gin.H{"message": "operator portal api is ready"})
	})

	// 公开鉴权接口不要求 bearer token。
	auth.RegisterPublicRoutes(api.Group("/auth"), authService)

	// 其余模块统一走登录态校验，后续可继续叠加 RBAC。
	protected := api.Group("")
	protected.Use(middleware.AuthRequired(authService))

	// 按业务域拆分路由分组，方便后续替换成 service/repository 实现。
	auth.RegisterProtectedRoutes(protected.Group("/auth"), authService)
	overview.RegisterRoutes(protected.Group("/overview"))
	iam.RegisterRoutes(protected.Group("/iam"), authService)
	tickets.RegisterRoutes(protected.Group("/tickets"))
	risk.RegisterRoutes(protected.Group("/risk"), authService)
	fleet.RegisterRoutes(protected.Group("/fleet"), authService)
	lobster.RegisterRoutes(protected.Group("/lobster"), authService)
	observability.RegisterRoutes(protected.Group("/observability"))
	audit.RegisterRoutes(protected.Group("/audit"))
	resilience.RegisterRoutes(protected.Group("/resilience"), authService)
	privacy.RegisterRoutes(protected.Group("/privacy"))
	i18n.RegisterRoutes(protected.Group("/i18n"))
	platform.RegisterRoutes(protected.Group("/platform"))

	return router
}
