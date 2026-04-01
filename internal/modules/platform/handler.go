package platform

import (
	"github.com/gin-gonic/gin"

	"super_admin/internal/modules"
	"super_admin/internal/platform/response"
)

// RegisterRoutes 注册基础平台能力展示接口。
func RegisterRoutes(r gin.IRouter) {
	r.GET("/capabilities", capabilities)
	r.GET("/modules", registeredModules)
}

// capabilities 返回基础平台能力清单。
func capabilities(c *gin.Context) {
	response.OK(c, []gin.H{
		{"name": "rest_api", "status": "designed"},
		{"name": "idempotency", "status": "planned"},
		{"name": "optimistic_lock", "status": "planned"},
		{"name": "request_id", "status": "implemented"},
		{"name": "permission_check", "status": "implemented"},
		{"name": "structured_logging", "status": "implemented"},
		{"name": "database_connection", "status": "implemented"},
		{"name": "error_code_registry", "status": "implemented"},
		{"name": "static_hosting", "status": "planned"},
	})
}

// registeredModules 返回后台模块目录。
func registeredModules(c *gin.Context) {
	response.OK(c, modules.Catalog())
}
