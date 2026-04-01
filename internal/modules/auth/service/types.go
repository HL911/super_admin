package service

import "time"

// Role 表示后台账号当前绑定的角色信息。
type Role struct {
	// ID 表示角色主键。
	ID int64
	// RoleCode 表示角色编码。
	RoleCode string
	// RoleName 表示角色名称。
	RoleName string
	// Modules 表示当前角色拥有的模块编码列表。
	Modules []string
}

// User 表示认证域中的后台账号资料。
type User struct {
	// ID 表示后台账号主键。
	ID int64
	// Username 表示唯一用户名。
	Username string
	// Email 表示后台账号邮箱。
	Email string
	// DisplayName 表示后台账号展示名称。
	DisplayName string
	// NeedChangePassword 表示当前账号是否需要强制改密。
	NeedChangePassword bool
	// Role 表示当前账号绑定的角色信息。
	Role Role
}

// Session 表示持久化后的登录会话信息。
type Session struct {
	// ID 表示会话记录主键。
	ID int64
	// User 表示该会话归属的后台账号资料。
	User User
	// Token 表示当前请求携带的原始 Bearer Token。
	Token string
	// ExpiresAt 表示会话过期时间。
	ExpiresAt time.Time
}

// LoginInput 描述账号密码登录所需参数。
type LoginInput struct {
	// Account 表示用户名或邮箱。
	Account string
	// Password 表示登录密码明文。
	Password string
	// RequestIP 表示请求来源 IP。
	RequestIP string
	// UserAgent 表示客户端标识。
	UserAgent string
}

// LoginOutput 描述登录成功后的返回结果。
type LoginOutput struct {
	// AccessToken 表示返回给前端的 Bearer Token 明文。
	AccessToken string
	// TokenType 表示令牌类型，当前固定为 Bearer。
	TokenType string
	// ExpiresAt 表示会话过期时间。
	ExpiresAt time.Time
	// User 表示登录成功后的后台账号资料。
	User User
}

// SendPasswordResetCodeInput 描述发送重置密码验证码所需参数。
type SendPasswordResetCodeInput struct {
	// Email 表示接收验证码的邮箱地址。
	Email string
	// RequestIP 表示请求来源 IP。
	RequestIP string
}

// SendCodeOutput 描述发送验证码成功后的返回结果。
type SendCodeOutput struct {
	// Email 表示验证码发送目标邮箱。
	Email string
	// Scene 表示验证码场景。
	Scene string
	// ExpiresIn 表示验证码距离过期的秒数。
	ExpiresIn int
	// Channel 表示验证码下发通道。
	Channel string
}

// ResetPasswordInput 描述重置密码接口所需参数。
type ResetPasswordInput struct {
	// Email 表示要重置的账号邮箱。
	Email string
	// Code 表示邮箱验证码明文。
	Code string
	// NewPassword 表示新的登录密码明文。
	NewPassword string
}

// SendStepUpCodeInput 描述发送 step-up 验证码所需参数。
type SendStepUpCodeInput struct {
	// UserID 表示当前登录后台账号主键。
	UserID int64
	// Email 表示当前登录后台账号邮箱。
	Email string
	// RequestIP 表示请求来源 IP。
	RequestIP string
}

// VerifyStepUpCodeInput 描述 step-up 验证所需参数。
type VerifyStepUpCodeInput struct {
	// UserID 表示当前登录后台账号主键。
	UserID int64
	// Email 表示当前登录后台账号邮箱。
	Email string
	// Code 表示验证码明文。
	Code string
}

// StepUpOutput 描述 step-up 校验成功后的返回结果。
type StepUpOutput struct {
	// Verified 表示当前验证码是否已通过校验。
	Verified bool
	// VerifiedAt 表示本次验证码通过校验的时间。
	VerifiedAt time.Time
}
