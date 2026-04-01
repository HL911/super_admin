package i18n

import (
	"github.com/gin-gonic/gin"

	"super_admin/internal/platform/response"
)

// RegisterRoutes 注册国际化治理模块接口。
func RegisterRoutes(r gin.IRouter) {
	r.GET("/locales", locales)
	r.GET("/messages", messages)
	r.GET("/enum-translations", enumTranslations)
	r.GET("/error-mappings", errorMappings)
	r.GET("/coverage-report", coverageReport)
}

// locales 返回支持的语言列表。
func locales(c *gin.Context) {
	response.OK(c, []gin.H{
		{"code": "en-US", "status": "active"},
		{"code": "zh-CN", "status": "active"},
	})
}

// messages 返回多语言消息列表。
func messages(c *gin.Context) {
	response.OK(c, []gin.H{
		{"key": "ticket.status.open", "locale": "en-US"},
	})
}

// enumTranslations 返回枚举翻译列表。
func enumTranslations(c *gin.Context) {
	response.OK(c, []gin.H{
		{"enum": "ticket_status", "value": "open", "locale": "zh-CN", "label": "处理中"},
	})
}

// errorMappings 返回错误码映射列表。
func errorMappings(c *gin.Context) {
	response.OK(c, []gin.H{
		{"code": "RISK_RULE_CONFLICT", "locale": "en-US", "message": "Risk rule version conflict"},
	})
}

// coverageReport 返回国际化覆盖率摘要。
func coverageReport(c *gin.Context) {
	response.OK(c, gin.H{
		"locale_count":       2,
		"message_coverage":   0.84,
		"enum_coverage":      0.76,
		"error_map_coverage": 0.91,
	})
}
