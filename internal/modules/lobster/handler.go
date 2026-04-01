package lobster

import (
	"github.com/gin-gonic/gin"

	"super_admin/internal/http/middleware"
	authservice "super_admin/internal/modules/auth/service"
	"super_admin/internal/platform/response"
)

// RegisterRoutes 注册 Lobster 运营域接口。
func RegisterRoutes(r gin.IRouter, authService *authservice.Service) {
	r.GET("/users", users)
	r.GET("/keys", keys)
	r.GET("/node-key-bindings", nodeKeyBindings)
	r.GET("/user-node-bindings", userNodeBindings)
	r.POST("/binding-approvals", middleware.StepUpRequired(authService), bindingApprovals)
	r.POST("/withdrawal-reviews", middleware.StepUpRequired(authService), withdrawalReviews)
	r.POST("/adjustments", middleware.StepUpRequired(authService), adjustments)
	r.POST("/notifications/replay", notificationsReplay)
	r.GET("/orders", orders)
	r.GET("/settlement-events", settlementEvents)
	r.GET("/settlement-items", settlementItems)
}

// users 返回运营侧用户列表。
func users(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "usr-2001", "status": "active"},
		{"id": "usr-2002", "status": "suspended"},
	})
}

// keys 返回 Key 申请列表。
func keys(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "key-1", "status": "approved"},
	})
}

// nodeKeyBindings 返回节点与 Key 绑定列表。
func nodeKeyBindings(c *gin.Context) {
	response.OK(c, []gin.H{
		{"node_id": "node-1", "key_id": "key-1", "status": "bound"},
	})
}

// userNodeBindings 返回用户与节点绑定列表。
func userNodeBindings(c *gin.Context) {
	response.OK(c, []gin.H{
		{"user_id": "usr-2001", "node_id": "node-1", "status": "pending"},
	})
}

// bindingApprovals 模拟绑定审批创建。
func bindingApprovals(c *gin.Context) {
	response.Created(c, gin.H{"approval_id": "bind-apr-1", "status": "pending"})
}

// withdrawalReviews 模拟划出审核创建。
func withdrawalReviews(c *gin.Context) {
	response.Created(c, gin.H{"review_id": "wd-review-1", "status": "under_review"})
}

// adjustments 模拟运营调账创建。
func adjustments(c *gin.Context) {
	response.Created(c, gin.H{"adjustment_id": "adj-1", "status": "queued"})
}

// notificationsReplay 模拟通知重放操作。
func notificationsReplay(c *gin.Context) {
	response.OK(c, gin.H{"replayed": true})
}

// orders 返回订单列表。
func orders(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "ord-1", "status": "settled"},
	})
}

// settlementEvents 返回结算事件列表。
func settlementEvents(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "settle-event-1", "status": "published"},
	})
}

// settlementItems 返回结算条目列表。
func settlementItems(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "settle-item-1", "amount": "1024.55"},
	})
}
