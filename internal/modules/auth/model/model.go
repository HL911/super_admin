package model

import (
	"time"

	"gorm.io/gorm"
)

// AdminUser 表示后台账号主表。
type AdminUser struct {
	// ID 表示后台账号主键。
	ID int64 `gorm:"column:id;primaryKey;autoIncrement"`
	// Username 表示唯一用户名，登录时可作为 account 使用。
	Username string `gorm:"column:username;size:64;not null"`
	// Email 表示唯一邮箱地址，登录和验证码场景都依赖该字段。
	Email string `gorm:"column:email;size:128;not null"`
	// PasswordHash 表示密码摘要，禁止存储明文密码。
	PasswordHash string `gorm:"column:password_hash;size:255;not null"`
	// DisplayName 表示后台展示名称。
	DisplayName string `gorm:"column:display_name;size:64;not null"`
	// RoleID 表示当前账号绑定的唯一角色主键。
	RoleID int64 `gorm:"column:role_id;not null;index"`
	// Role 表示当前账号绑定的角色信息。
	Role AdminRole `gorm:"foreignKey:RoleID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	// Status 表示账号状态，约定值为 active 或 disabled。
	Status string `gorm:"column:status;size:20;not null;default:active"`
	// FailedLoginCount 表示连续密码登录失败次数。
	FailedLoginCount int `gorm:"column:failed_login_count;not null;default:0"`
	// LockUntil 表示临时锁定截止时间，为空表示当前未锁定。
	LockUntil *time.Time `gorm:"column:lock_until"`
	// LastLoginAt 表示最近一次成功登录时间。
	LastLoginAt *time.Time `gorm:"column:last_login_at"`
	// LastLoginIP 表示最近一次成功登录来源 IP。
	LastLoginIP string `gorm:"column:last_login_ip;size:64"`
	// NeedChangePassword 表示当前账号是否需要强制修改密码。
	NeedChangePassword bool `gorm:"column:need_change_password;not null;default:false"`
	// PasswordChangedAt 表示最近一次修改密码时间。
	PasswordChangedAt *time.Time `gorm:"column:password_changed_at"`
	// CreatedAt 表示记录创建时间。
	CreatedAt time.Time `gorm:"column:created_at;not null;autoCreateTime"`
	// UpdatedAt 表示记录更新时间。
	UpdatedAt time.Time `gorm:"column:updated_at;not null;autoUpdateTime"`
	// DeletedAt 表示软删除时间。
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName 指定后台账号表名。
func (AdminUser) TableName() string {
	return "admin_users"
}

// AdminRole 表示后台角色及模块权限定义表。
type AdminRole struct {
	// ID 表示角色主键。
	ID int64 `gorm:"column:id;primaryKey;autoIncrement"`
	// RoleCode 表示角色编码。
	RoleCode string `gorm:"column:role_code;size:64;not null;uniqueIndex"`
	// RoleName 表示角色名称。
	RoleName string `gorm:"column:role_name;size:64;not null"`
	// Modules 表示当前角色拥有的模块编码列表。
	Modules []string `gorm:"column:modules;serializer:json;type:jsonb;not null"`
	// Status 表示角色状态，约定值为 active 或 disabled。
	Status string `gorm:"column:status;size:20;not null;default:active"`
	// CreatedAt 表示记录创建时间。
	CreatedAt time.Time `gorm:"column:created_at;not null;autoCreateTime"`
	// UpdatedAt 表示记录更新时间。
	UpdatedAt time.Time `gorm:"column:updated_at;not null;autoUpdateTime"`
}

// TableName 指定后台角色表名。
func (AdminRole) TableName() string {
	return "admin_roles"
}

// AdminSession 表示持久化登录会话表。
type AdminSession struct {
	// ID 表示会话主键。
	ID int64 `gorm:"column:id;primaryKey;autoIncrement"`
	// UserID 表示当前会话归属的后台账号主键。
	UserID int64 `gorm:"column:user_id;not null;index"`
	// TokenHash 表示 Bearer Token 的摘要值。
	TokenHash string `gorm:"column:token_hash;size:64;not null;uniqueIndex"`
	// LoginType 表示本次登录来源，当前固定为 password。
	LoginType string `gorm:"column:login_type;size:20;not null;default:password"`
	// ExpiresAt 表示会话过期时间。
	ExpiresAt time.Time `gorm:"column:expires_at;not null;index"`
	// LastSeenAt 表示最近一次访问时间。
	LastSeenAt time.Time `gorm:"column:last_seen_at;not null"`
	// RevokedAt 表示会话撤销时间。
	RevokedAt *time.Time `gorm:"column:revoked_at;index"`
	// LoginIP 表示创建会话时的来源 IP。
	LoginIP string `gorm:"column:login_ip;size:64"`
	// UserAgent 表示创建会话时的客户端标识。
	UserAgent string `gorm:"column:user_agent;size:255"`
	// CreatedAt 表示记录创建时间。
	CreatedAt time.Time `gorm:"column:created_at;not null;autoCreateTime"`
}

// TableName 指定后台会话表名。
func (AdminSession) TableName() string {
	return "admin_sessions"
}

// AdminVerifyCode 表示统一验证码记录表。
type AdminVerifyCode struct {
	// ID 表示验证码记录主键。
	ID int64 `gorm:"column:id;primaryKey;autoIncrement"`
	// UserID 表示验证码归属的后台账号主键。
	UserID int64 `gorm:"column:user_id;not null;index"`
	// Email 表示本次验证码目标邮箱。
	Email string `gorm:"column:email;size:128;not null"`
	// Scene 表示验证码场景，例如 reset_password 或 step_up。
	Scene string `gorm:"column:scene;size:32;not null"`
	// CodeHash 表示验证码摘要。
	CodeHash string `gorm:"column:code_hash;size:64;not null"`
	// ExpiresAt 表示验证码过期时间。
	ExpiresAt time.Time `gorm:"column:expires_at;not null;index"`
	// ConsumedAt 表示验证码消费时间。
	ConsumedAt *time.Time `gorm:"column:consumed_at"`
	// RequestIP 表示请求来源 IP。
	RequestIP string `gorm:"column:request_ip;size:64"`
	// CreatedAt 表示记录创建时间。
	CreatedAt time.Time `gorm:"column:created_at;not null;autoCreateTime"`
}

// TableName 指定统一验证码表名。
func (AdminVerifyCode) TableName() string {
	return "admin_verify_codes"
}
