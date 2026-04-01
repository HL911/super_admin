package fleet

import (
	"github.com/gin-gonic/gin"

	"super_admin/internal/http/middleware"
	authservice "super_admin/internal/modules/auth/service"
	"super_admin/internal/platform/response"
)

// RegisterRoutes 注册机队管理模块接口。
func RegisterRoutes(r gin.IRouter, authService *authservice.Service) {
	r.GET("/nodes", nodes)
	r.GET("/nodes/:id/status", nodeStatus)
	r.POST("/nodes/:id/commands", middleware.StepUpRequired(authService), dispatchCommand)
	r.GET("/commands/:id", commandStatus)
	r.GET("/batch-actions", batchActions)
	r.GET("/reconciliation-tasks", reconciliationTasks)
}

// nodes 返回节点列表。
func nodes(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "node-1", "status": "online", "region": "ap-sg"},
		{"id": "node-2", "status": "offline", "region": "us-va"},
	})
}

// nodeStatus 返回指定节点状态。
func nodeStatus(c *gin.Context) {
	response.OK(c, gin.H{
		"id":        c.Param("id"),
		"status":    "online",
		"cpu_load":  0.42,
		"last_seen": "2026-03-30 12:00:00",
	})
}

// dispatchCommand 模拟向节点下发命令。
func dispatchCommand(c *gin.Context) {
	response.Created(c, gin.H{
		"command_id": "cmd-10001",
		"node_id":    c.Param("id"),
		"status":     "queued",
	})
}

// commandStatus 返回指定命令执行状态。
func commandStatus(c *gin.Context) {
	response.OK(c, gin.H{
		"command_id": c.Param("id"),
		"status":     "running",
	})
}

// batchActions 返回批量动作任务列表。
func batchActions(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "batch-1", "type": "restart", "status": "running"},
	})
}

// reconciliationTasks 返回对账任务列表。
func reconciliationTasks(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "recon-1", "status": "scheduled"},
	})
}
