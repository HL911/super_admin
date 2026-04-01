package risk

import (
	"time"

	"github.com/gin-gonic/gin"

	"super_admin/internal/http/middleware"
	authservice "super_admin/internal/modules/auth/service"
	"super_admin/internal/platform/response"
	"super_admin/internal/platform/timefmt"
)

// RegisterRoutes 注册风控模块接口，并对高风险审批加 step-up 保护。
func RegisterRoutes(r gin.IRouter, authService *authservice.Service) {
	r.GET("/cases", cases)
	r.GET("/actions", actions)
	r.GET("/rules", rules)
	r.GET("/rules/:id/versions", ruleVersions)
	r.GET("/shadow-reports", shadowReports)
	r.GET("/alerts", alerts)
	r.POST("/action-approvals", middleware.StepUpRequired(authService), approveAction)
}

// cases 返回风险案例列表。
func cases(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "risk-case-1", "severity": "high", "status": "investigating"},
		{"id": "risk-case-2", "severity": "medium", "status": "mitigated"},
	})
}

// actions 返回风险动作列表。
func actions(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "risk-action-1", "type": "freeze_withdrawal", "status": "pending"},
		{"id": "risk-action-2", "type": "manual_review", "status": "approved"},
	})
}

// rules 返回风险规则列表。
func rules(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "rule-1", "name": "high-velocity-withdrawal", "version": 4},
		{"id": "rule-2", "name": "abnormal-login-cluster", "version": 2},
	})
}

// ruleVersions 返回指定规则的版本历史。
func ruleVersions(c *gin.Context) {
	response.OK(c, []gin.H{
		{"rule_id": c.Param("id"), "version": 4, "status": "active"},
		{"rule_id": c.Param("id"), "version": 3, "status": "archived"},
	})
}

// shadowReports 返回 Shadow Report 列表。
func shadowReports(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "shadow-1", "rule_id": "rule-1", "generated_at": timefmt.Format(time.Now().Add(-30 * time.Minute))},
	})
}

// alerts 返回风险告警列表。
func alerts(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "alert-1", "severity": "critical", "status": "open"},
		{"id": "alert-2", "severity": "high", "status": "acknowledged"},
	})
}

// approveAction 模拟风险动作审批。
func approveAction(c *gin.Context) {
	response.OK(c, gin.H{
		"approval_id": "risk-apr-1",
		"status":      "approved",
	})
}
