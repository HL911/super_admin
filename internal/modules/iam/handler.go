package iam

import (
	"github.com/gin-gonic/gin"

	"super_admin/internal/http/middleware"
	authservice "super_admin/internal/modules/auth/service"
	"super_admin/internal/platform/response"
	"super_admin/internal/platform/timefmt"
)

// RegisterRoutes 注册 IAM 模块接口，包括角色、用户与审批治理。
func RegisterRoutes(r gin.IRouter, authService *authservice.Service) {
	r.GET("/roles", roles)
	r.GET("/users", users)
	r.POST("/users/:id/roles", bindRoles)
	r.GET("/action-policies", policies)
	r.POST("/approval-requests", createApprovalRequest)
	r.POST("/approval-requests/:id/decisions", middleware.StepUpRequired(authService), decideApprovalRequest)
	r.POST("/break-glass", middleware.StepUpRequired(authService), breakGlass)
}

// roles 返回角色列表。
func roles(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "role-operator-admin", "name": "operator_admin"},
		{"id": "role-risk-analyst", "name": "risk_analyst"},
	})
}

// users 返回操作员用户列表。
func users(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "op-1001", "email": "alice@pincermarket.local", "roles": []string{"operator_admin"}},
		{"id": "op-1002", "email": "bob@pincermarket.local", "roles": []string{"risk_analyst"}},
	})
}

// bindRoles 模拟为用户绑定角色。
func bindRoles(c *gin.Context) {
	response.Created(c, gin.H{
		"user_id": c.Param("id"),
		"status":  "roles_bound",
	})
}

// policies 返回动作策略列表。
func policies(c *gin.Context) {
	response.OK(c, []gin.H{
		{"action": "risk.action.approve", "effect": "allow", "requires_step_up": true},
		{"action": "ticket.transition", "effect": "allow", "requires_step_up": false},
	})
}

// createApprovalRequest 模拟创建审批请求。
func createApprovalRequest(c *gin.Context) {
	response.Created(c, gin.H{
		"approval_request_id": "apr-10001",
		"status":              "pending",
	})
}

// decideApprovalRequest 模拟审批请求决策。
func decideApprovalRequest(c *gin.Context) {
	response.OK(c, gin.H{
		"approval_request_id": c.Param("id"),
		"status":              "approved",
		"decided_at":          timefmt.Now(),
	})
}

// breakGlass 模拟紧急授权开通流程。
func breakGlass(c *gin.Context) {
	response.OK(c, gin.H{
		"grant_id":    "bg-10001",
		"status":      "active",
		"expires_in":  1800,
		"granted_for": "risk.action.override",
	})
}
