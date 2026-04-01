package observability

import (
	"github.com/gin-gonic/gin"

	"super_admin/internal/platform/response"
)

// RegisterRoutes 注册可观测性查询接口。
func RegisterRoutes(r gin.IRouter) {
	r.GET("/subsystems", subsystems)
	r.GET("/health-snapshots", healthSnapshots)
	r.GET("/business-events", businessEvents)
	r.GET("/databases", databases)
	r.GET("/runtime-status", runtimeStatus)
}

// subsystems 返回子系统列表。
func subsystems(c *gin.Context) {
	response.OK(c, []gin.H{
		{"name": "operator-api", "owner": "platform"},
		{"name": "lobster-service", "owner": "operations"},
	})
}

// healthSnapshots 返回健康快照列表。
func healthSnapshots(c *gin.Context) {
	response.OK(c, []gin.H{
		{"subsystem": "operator-api", "status": "up"},
		{"subsystem": "risk-engine", "status": "degraded"},
	})
}

// businessEvents 返回业务事件流摘要。
func businessEvents(c *gin.Context) {
	response.OK(c, []gin.H{
		{"event_type": "withdrawal.created", "partition": 2},
		{"event_type": "risk.alert.opened", "partition": 5},
	})
}

// databases 返回数据库目录信息。
func databases(c *gin.Context) {
	response.OK(c, []gin.H{
		{"name": "operator_portal", "engine": "postgres"},
		{"name": "audit_store", "engine": "clickhouse"},
	})
}

// runtimeStatus 返回运行时状态摘要。
func runtimeStatus(c *gin.Context) {
	response.OK(c, gin.H{
		"goroutines": 12,
		"uptime":     "72h",
	})
}
