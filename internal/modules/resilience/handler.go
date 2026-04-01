package resilience

import (
	"github.com/gin-gonic/gin"

	"super_admin/internal/http/middleware"
	authservice "super_admin/internal/modules/auth/service"
	"super_admin/internal/platform/response"
)

// RegisterRoutes 注册韧性治理模块接口。
func RegisterRoutes(r gin.IRouter, authService *authservice.Service) {
	r.GET("/locks", locks)
	r.GET("/conflicts", conflicts)
	r.POST("/locks/release", middleware.StepUpRequired(authService), releaseLock)
}

// locks 返回资源锁列表。
func locks(c *gin.Context) {
	response.OK(c, []gin.H{
		{"resource": "withdrawal:usr-2001", "holder": "op-1001", "version": 3},
	})
}

// conflicts 返回并发冲突事件列表。
func conflicts(c *gin.Context) {
	response.OK(c, []gin.H{
		{"resource": "risk-case-1", "reason": "version_conflict"},
	})
}

// releaseLock 模拟释放资源锁。
func releaseLock(c *gin.Context) {
	response.OK(c, gin.H{"released": true})
}
