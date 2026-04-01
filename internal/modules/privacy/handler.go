package privacy

import (
	"github.com/gin-gonic/gin"

	"super_admin/internal/platform/response"
)

// RegisterRoutes 注册隐私治理模块接口。
func RegisterRoutes(r gin.IRouter) {
	r.GET("/erasure-requests", erasureRequests)
	r.GET("/subject-keys", subjectKeys)
	r.GET("/masking-policies", maskingPolicies)
	r.GET("/config", config)
}

// erasureRequests 返回擦除请求列表。
func erasureRequests(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "erase-1", "status": "pending"},
	})
}

// subjectKeys 返回主体键列表。
func subjectKeys(c *gin.Context) {
	response.OK(c, []gin.H{
		{"subject_id": "usr-2001", "key": "masked:abc123"},
	})
}

// maskingPolicies 返回脱敏策略列表。
func maskingPolicies(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "mask-1", "field": "email", "strategy": "partial"},
	})
}

// config 返回隐私治理配置摘要。
func config(c *gin.Context) {
	response.OK(c, gin.H{
		"default_retention_days": 30,
	})
}
