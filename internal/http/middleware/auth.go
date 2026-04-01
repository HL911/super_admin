package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	authservice "super_admin/internal/modules/auth/service"
	"super_admin/internal/platform/apperror"
	"super_admin/internal/platform/response"
)

const actorKey = "actor"
const sessionKey = "session"

// Role 表示当前登录账号上下文中的角色信息。
type Role struct {
	// ID 表示角色主键。
	ID int64 `json:"id"`
	// RoleCode 表示角色编码。
	RoleCode string `json:"roleCode"`
	// RoleName 表示角色名称。
	RoleName string `json:"roleName"`
}

// Actor 表示当前已登录后台账号的最小身份信息。
type Actor struct {
	// ID 表示后台账号主键。
	ID int64 `json:"id"`
	// Username 表示后台账号用户名。
	Username string `json:"username"`
	// Email 表示后台账号邮箱。
	Email string `json:"email"`
	// DisplayName 表示后台账号展示名称。
	DisplayName string `json:"displayName"`
	// NeedChangePassword 表示当前账号是否需要强制改密。
	NeedChangePassword bool `json:"needChangePassword"`
	// Role 表示当前账号绑定的角色信息。
	Role Role `json:"role"`
	// Modules 表示当前账号可访问的模块编码列表。
	Modules []string `json:"modules"`
}

// Session 表示通过 Bearer Token 解析得到的当前登录会话信息。
type Session struct {
	// ID 表示数据库中的会话主键。
	ID int64
	// UserID 表示当前会话归属的后台账号主键。
	UserID int64
	// Token 表示当前请求携带的原始 Bearer Token。
	Token string
}

// AuthRequired 校验 Bearer Token，并把账号身份和会话放进上下文。
func AuthRequired(authService *authservice.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := bearerToken(c.GetHeader("Authorization"))
		if token == "" {
			response.Fail(c, apperror.Unauthorized())
			c.Abort()
			return
		}

		session, err := authService.AuthenticateAccessToken(c.Request.Context(), token)
		if err != nil {
			response.Fail(c, err)
			c.Abort()
			return
		}

		c.Set(actorKey, Actor{
			ID:                 session.User.ID,
			Username:           session.User.Username,
			Email:              session.User.Email,
			DisplayName:        session.User.DisplayName,
			NeedChangePassword: session.User.NeedChangePassword,
			Role: Role{
				ID:       session.User.Role.ID,
				RoleCode: session.User.Role.RoleCode,
				RoleName: session.User.Role.RoleName,
			},
			Modules: session.User.Role.Modules,
		})
		c.Set(sessionKey, Session{
			ID:     session.ID,
			UserID: session.User.ID,
			Token:  token,
		})
		c.Next()
	}
}

// StepUpRequired 用于高风险操作的二次确认校验。
func StepUpRequired(authService *authservice.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		code := strings.TrimSpace(c.GetHeader("X-Step-Up-Code"))
		if code == "" {
			response.Fail(c, apperror.Forbidden("当前操作需要二次校验"))
			c.Abort()
			return
		}

		actor := CurrentActor(c)
		if err := authService.ValidateStepUpCode(c.Request.Context(), authservice.VerifyStepUpCodeInput{
			UserID: actor.ID,
			Email:  actor.Email,
			Code:   code,
		}); err != nil {
			response.Fail(c, err)
			c.Abort()
			return
		}

		c.Next()
	}
}

// CurrentActor 从上下文中取出当前后台账号信息。
func CurrentActor(c *gin.Context) Actor {
	raw, ok := c.Get(actorKey)
	if !ok {
		return Actor{}
	}

	actor, ok := raw.(Actor)
	if !ok {
		return Actor{}
	}

	return actor
}

// CurrentSession 从上下文中取出当前 Bearer 会话信息。
func CurrentSession(c *gin.Context) Session {
	raw, ok := c.Get(sessionKey)
	if !ok {
		return Session{}
	}

	session, ok := raw.(Session)
	if !ok {
		return Session{}
	}

	return session
}

// bearerToken 从 Authorization 请求头中提取 Bearer Token。
func bearerToken(header string) string {
	trimmed := strings.TrimSpace(header)
	if trimmed == "" {
		return ""
	}

	parts := strings.SplitN(trimmed, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}

	return strings.TrimSpace(parts[1])
}
