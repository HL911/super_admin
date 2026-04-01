package audit

import (
	"github.com/gin-gonic/gin"

	"super_admin/internal/platform/response"
)

// RegisterRoutes 注册审计查询与导出接口。
func RegisterRoutes(r gin.IRouter) {
	r.GET("/events", events)
	r.GET("/traces", traces)
	r.GET("/export", export)
}

// events 返回审计事件列表。
func events(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "aud-1", "event_type": "ticket.transition", "actor": "op-1001"},
		{"id": "aud-2", "event_type": "risk.action.approve", "actor": "op-1002"},
	})
}

// traces 返回操作追踪聚合结果。
func traces(c *gin.Context) {
	response.OK(c, []gin.H{
		{"trace_id": "trc-10001", "event_count": 4},
		{"trace_id": "trc-10002", "event_count": 7},
	})
}

// export 模拟创建审计导出任务。
func export(c *gin.Context) {
	response.OK(c, gin.H{"job_id": "audit-export-1", "status": "queued"})
}
