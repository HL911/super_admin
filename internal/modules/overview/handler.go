package overview

import (
	"time"

	"github.com/gin-gonic/gin"

	"super_admin/internal/platform/response"
	"super_admin/internal/platform/timefmt"
)

// RegisterRoutes 注册总览模块的查询接口。
func RegisterRoutes(r gin.IRouter) {
	r.GET("/health", health)
	r.GET("/dashboard", dashboard)
	r.GET("/events", events)
	r.GET("/tasks", tasks)
	r.GET("/shortcuts", shortcuts)
}

// health 返回系统健康检查摘要。
func health(c *gin.Context) {
	response.OK(c, gin.H{
		"status": "healthy",
		"checks": []gin.H{
			{"name": "operator-api", "status": "up"},
			{"name": "risk-engine", "status": "degraded"},
			{"name": "audit-store", "status": "up"},
		},
	})
}

// dashboard 返回总览仪表盘指标。
func dashboard(c *gin.Context) {
	response.OK(c, gin.H{
		"active_incidents":  3,
		"pending_approvals": 8,
		"open_tickets":      17,
		"generated_at":      timefmt.Now(),
	})
}

// events 返回近期业务事件列表。
func events(c *gin.Context) {
	response.OK(c, []gin.H{
		{"type": "ticket.created", "trace_id": "trc-10001", "at": timefmt.Format(time.Now().Add(-10 * time.Minute))},
		{"type": "risk.alert.opened", "trace_id": "trc-10002", "at": timefmt.Format(time.Now().Add(-6 * time.Minute))},
	})
}

// tasks 返回待处理任务概览。
func tasks(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "task-1", "title": "Review break-glass request", "priority": "P0"},
		{"id": "task-2", "title": "Resolve withdrawal ticket", "priority": "P1"},
	})
}

// shortcuts 返回模块快捷入口列表。
func shortcuts(c *gin.Context) {
	response.OK(c, []gin.H{
		{"module": "iam", "path": "/api/v1/iam/users"},
		{"module": "tickets", "path": "/api/v1/tickets"},
		{"module": "risk", "path": "/api/v1/risk/alerts"},
	})
}
