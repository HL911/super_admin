package tickets

import (
	"time"

	"github.com/gin-gonic/gin"

	"super_admin/internal/platform/response"
	"super_admin/internal/platform/timefmt"
)

// RegisterRoutes 注册客服工单模块接口。
func RegisterRoutes(r gin.IRouter) {
	r.POST("", createTicket)
	r.GET("", listTickets)
	r.GET("/:id", ticketDetail)
	r.POST("/:id/transitions", transitionTicket)
	r.GET("/:id/timeline", timeline)
}

// createTicket 模拟创建一张工单。
func createTicket(c *gin.Context) {
	response.Created(c, gin.H{
		"ticket_id": "tkt-10001",
		"status":    "open",
	})
}

// listTickets 返回工单列表。
func listTickets(c *gin.Context) {
	response.OK(c, []gin.H{
		{"id": "tkt-10001", "status": "open", "priority": "P1", "user_id": "usr-2001"},
		{"id": "tkt-10002", "status": "pending", "priority": "P0", "user_id": "usr-2002"},
	})
}

// ticketDetail 返回指定工单详情。
func ticketDetail(c *gin.Context) {
	response.OK(c, gin.H{
		"id":          c.Param("id"),
		"status":      "open",
		"priority":    "P1",
		"description": "Withdrawal review is waiting for operator confirmation.",
	})
}

// transitionTicket 模拟工单状态流转。
func transitionTicket(c *gin.Context) {
	response.OK(c, gin.H{
		"id":         c.Param("id"),
		"new_status": "resolved",
	})
}

// timeline 返回工单时间线记录。
func timeline(c *gin.Context) {
	response.OK(c, []gin.H{
		{"event": "created", "at": timefmt.Format(time.Now().Add(-2 * time.Hour))},
		{"event": "assigned", "at": timefmt.Format(time.Now().Add(-90 * time.Minute))},
		{"event": "resolved", "at": timefmt.Format(time.Now().Add(-20 * time.Minute))},
	})
}
