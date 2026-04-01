package auth

import (
	"github.com/gin-gonic/gin"

	"super_admin/internal/http/middleware"
	authservice "super_admin/internal/modules/auth/service"
	"super_admin/internal/platform/apperror"
	"super_admin/internal/platform/response"
	"super_admin/internal/platform/timefmt"
)

// loginRequest 表示账号密码登录接口请求体。
type loginRequest struct {
	// Account 表示用户名或邮箱。
	Account string `json:"account"`
	// Password 表示登录密码明文。
	Password string `json:"password"`
}

// passwordResetCodeRequest 表示发送重置密码验证码接口请求体。
type passwordResetCodeRequest struct {
	// Email 表示接收验证码的邮箱。
	Email string `json:"email"`
}

// passwordResetRequest 表示重置密码接口请求体。
type passwordResetRequest struct {
	// Email 表示待重置的邮箱。
	Email string `json:"email"`
	// Code 表示验证码明文。
	Code string `json:"code"`
	// NewPassword 表示新的登录密码。
	NewPassword string `json:"newPassword"`
}

// stepUpVerifyRequest 表示 step-up 验证接口请求体。
type stepUpVerifyRequest struct {
	// Code 表示二次校验验证码明文。
	Code string `json:"code"`
}

// handler 聚合认证模块 HTTP 层依赖。
type handler struct {
	// authService 表示后台账号认证服务。
	authService *authservice.Service
}

// RegisterPublicRoutes 注册登录前可访问的认证接口。
func RegisterPublicRoutes(r gin.IRouter, authService *authservice.Service) {
	h := handler{authService: authService}
	r.POST("/login", h.login)
	r.POST("/password/reset-code", h.sendPasswordResetCode)
	r.POST("/password/reset", h.resetPassword)
}

// RegisterProtectedRoutes 注册登录后可访问的会话和二次校验接口。
func RegisterProtectedRoutes(r gin.IRouter, authService *authservice.Service) {
	h := handler{authService: authService}
	r.GET("/me", h.me)
	r.POST("/logout", h.logout)

	stepUp := r.Group("/step-up")
	stepUp.POST("/send-code", h.sendStepUpCode)
	stepUp.POST("/verify", h.verifyStepUpCode)
}

// login 处理账号密码登录并返回访问令牌。
func (h handler) login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Account == "" || req.Password == "" {
		response.Fail(c, apperror.Validation("参数校验失败：账号和密码不能为空").WithCause(err))
		return
	}

	result, err := h.authService.Login(c.Request.Context(), authservice.LoginInput{
		Account:   req.Account,
		Password:  req.Password,
		RequestIP: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})
	if err != nil {
		response.Fail(c, err)
		return
	}

	response.OK(c, gin.H{
		"accessToken": result.AccessToken,
		"tokenType":   result.TokenType,
		"expiresAt":   timefmt.Format(result.ExpiresAt),
		"user": gin.H{
			"id":                 result.User.ID,
			"username":           result.User.Username,
			"email":              result.User.Email,
			"displayName":        result.User.DisplayName,
			"needChangePassword": result.User.NeedChangePassword,
			"role": gin.H{
				"id":       result.User.Role.ID,
				"roleCode": result.User.Role.RoleCode,
				"roleName": result.User.Role.RoleName,
			},
			"modules": result.User.Role.Modules,
		},
	})
}

// sendPasswordResetCode 发送找回密码验证码。
func (h handler) sendPasswordResetCode(c *gin.Context) {
	var req passwordResetCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Email == "" {
		response.Fail(c, apperror.Validation("参数校验失败：邮箱不能为空").WithCause(err))
		return
	}

	result, err := h.authService.SendPasswordResetCode(c.Request.Context(), authservice.SendPasswordResetCodeInput{
		Email:     req.Email,
		RequestIP: c.ClientIP(),
	})
	if err != nil {
		response.Fail(c, err)
		return
	}

	response.OK(c, gin.H{
		"email":     result.Email,
		"scene":     result.Scene,
		"expiresIn": result.ExpiresIn,
		"channel":   result.Channel,
	})
}

// resetPassword 校验验证码并更新登录密码。
func (h handler) resetPassword(c *gin.Context) {
	var req passwordResetRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Email == "" || req.Code == "" || req.NewPassword == "" {
		response.Fail(c, apperror.Validation("参数校验失败：邮箱、验证码和新密码不能为空").WithCause(err))
		return
	}

	if err := h.authService.ResetPassword(c.Request.Context(), authservice.ResetPasswordInput{
		Email:       req.Email,
		Code:        req.Code,
		NewPassword: req.NewPassword,
	}); err != nil {
		response.Fail(c, err)
		return
	}

	response.OK(c, gin.H{"reset": true})
}

// me 返回当前登录账号信息、角色和模块列表。
func (h handler) me(c *gin.Context) {
	actor := middleware.CurrentActor(c)
	response.OK(c, gin.H{
		"id":                 actor.ID,
		"username":           actor.Username,
		"email":              actor.Email,
		"displayName":        actor.DisplayName,
		"needChangePassword": actor.NeedChangePassword,
		"role": gin.H{
			"id":       actor.Role.ID,
			"roleCode": actor.Role.RoleCode,
			"roleName": actor.Role.RoleName,
		},
		"modules": actor.Modules,
	})
}

// logout 撤销当前 Bearer 会话。
func (h handler) logout(c *gin.Context) {
	session := middleware.CurrentSession(c)
	if err := h.authService.LogoutAccessToken(c.Request.Context(), session.Token); err != nil {
		response.Fail(c, err)
		return
	}

	response.OK(c, gin.H{"loggedOut": true})
}

// sendStepUpCode 为当前登录账号发送二次校验验证码。
func (h handler) sendStepUpCode(c *gin.Context) {
	actor := middleware.CurrentActor(c)
	result, err := h.authService.SendStepUpCode(c.Request.Context(), authservice.SendStepUpCodeInput{
		UserID:    actor.ID,
		Email:     actor.Email,
		RequestIP: c.ClientIP(),
	})
	if err != nil {
		response.Fail(c, err)
		return
	}

	response.OK(c, gin.H{
		"email":     result.Email,
		"scene":     result.Scene,
		"expiresIn": result.ExpiresIn,
		"channel":   result.Channel,
	})
}

// verifyStepUpCode 校验当前登录账号提交的二次验证码。
func (h handler) verifyStepUpCode(c *gin.Context) {
	actor := middleware.CurrentActor(c)

	var req stepUpVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Code == "" {
		response.Fail(c, apperror.Validation("参数校验失败：验证码不能为空").WithCause(err))
		return
	}

	result, err := h.authService.VerifyStepUpCode(c.Request.Context(), authservice.VerifyStepUpCodeInput{
		UserID: actor.ID,
		Email:  actor.Email,
		Code:   req.Code,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}

	response.OK(c, gin.H{
		"verified":   result.Verified,
		"verifiedAt": timefmt.Format(result.VerifiedAt),
	})
}
