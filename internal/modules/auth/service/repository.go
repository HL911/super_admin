package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	authmodel "super_admin/internal/modules/auth/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Repository 负责认证模块的数据库访问。
type Repository struct {
	// db 表示共享 GORM 数据库实例。
	db *gorm.DB
}

// loginCandidate 表示密码登录时需要的账号安全状态。
type loginCandidate struct {
	// User 表示当前匹配到的后台账号。
	User authmodel.AdminUser
}

// NewRepository 构造认证模块仓储实例。
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// FindUserByAccount 按用户名或邮箱查询后台账号及其角色。
func (r *Repository) FindUserByAccount(ctx context.Context, account string) (loginCandidate, error) {
	query := r.db.WithContext(ctx).Model(&authmodel.AdminUser{}).Preload("Role")
	trimmedAccount := strings.TrimSpace(account)
	if strings.Contains(trimmedAccount, "@") {
		query = query.Where("LOWER(email) = LOWER(?)", trimmedAccount)
	} else {
		query = query.Where("LOWER(username) = LOWER(?)", trimmedAccount)
	}

	var user authmodel.AdminUser
	if err := query.First(&user).Error; err != nil {
		return loginCandidate{}, fmt.Errorf("query user by account: %w", err)
	}

	return loginCandidate{User: user}, nil
}

// FindActiveUserByEmail 按邮箱查询启用中的后台账号。
func (r *Repository) FindActiveUserByEmail(ctx context.Context, email string) (User, error) {
	var user authmodel.AdminUser
	if err := r.db.WithContext(ctx).
		Model(&authmodel.AdminUser{}).
		Preload("Role").
		Where("LOWER(email) = LOWER(?)", strings.TrimSpace(email)).
		Where("status = ?", userStatusActive).
		First(&user).Error; err != nil {
		return User{}, fmt.Errorf("query active user by email: %w", err)
	}

	return mapUser(user), nil
}

// FindActiveUserByID 按主键查询启用中的后台账号。
func (r *Repository) FindActiveUserByID(ctx context.Context, userID int64) (User, error) {
	var user authmodel.AdminUser
	if err := r.db.WithContext(ctx).
		Model(&authmodel.AdminUser{}).
		Preload("Role").
		Where("id = ?", userID).
		Where("status = ?", userStatusActive).
		First(&user).Error; err != nil {
		return User{}, fmt.Errorf("query active user by id: %w", err)
	}

	return mapUser(user), nil
}

// RecordFailedLogin 更新连续失败次数和临时锁定信息。
func (r *Repository) RecordFailedLogin(ctx context.Context, userID int64, failedCount int, lockUntil *time.Time, now time.Time) error {
	updates := map[string]any{
		"failed_login_count": failedCount,
		"lock_until":         lockUntil,
		"updated_at":         now,
	}
	if err := r.db.WithContext(ctx).
		Model(&authmodel.AdminUser{}).
		Where("id = ?", userID).
		Updates(updates).Error; err != nil {
		return fmt.Errorf("update failed login state: %w", err)
	}

	return nil
}

// CreateSessionAfterLogin 在成功登录后清理锁定状态并写入新会话。
func (r *Repository) CreateSessionAfterLogin(ctx context.Context, userID int64, tokenHash, requestIP, userAgent string, expiresAt, now time.Time) (int64, error) {
	var sessionID int64
	if err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&authmodel.AdminUser{}).
			Where("id = ?", userID).
			Updates(map[string]any{
				"failed_login_count": 0,
				"lock_until":         nil,
				"last_login_at":      now,
				"last_login_ip":      requestIP,
				"updated_at":         now,
			}).Error; err != nil {
			return fmt.Errorf("reset login failure state: %w", err)
		}

		record := authmodel.AdminSession{
			UserID:     userID,
			TokenHash:  tokenHash,
			LoginType:  loginTypePassword,
			ExpiresAt:  expiresAt,
			LastSeenAt: now,
			LoginIP:    requestIP,
			UserAgent:  userAgent,
		}
		if err := tx.Create(&record).Error; err != nil {
			return fmt.Errorf("create session: %w", err)
		}

		sessionID = record.ID
		return nil
	}); err != nil {
		return 0, err
	}

	return sessionID, nil
}

// CreateVerifyCode 写入新的验证码记录。
func (r *Repository) CreateVerifyCode(ctx context.Context, userID int64, email, scene, codeHash, requestIP string, expiresAt time.Time) error {
	record := authmodel.AdminVerifyCode{
		UserID:    userID,
		Email:     strings.TrimSpace(email),
		Scene:     scene,
		CodeHash:  codeHash,
		ExpiresAt: expiresAt,
		RequestIP: requestIP,
	}
	if err := r.db.WithContext(ctx).Create(&record).Error; err != nil {
		return fmt.Errorf("create verify code: %w", err)
	}

	return nil
}

// ResetPasswordWithCode 校验并消费重置密码验证码，同时更新密码与会话状态。
func (r *Repository) ResetPasswordWithCode(ctx context.Context, email, codeHash, passwordHash string, now time.Time) error {
	if err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var code authmodel.AdminVerifyCode
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("LOWER(email) = LOWER(?)", strings.TrimSpace(email)).
			Where("scene = ?", verifySceneResetPassword).
			Where("code_hash = ?", codeHash).
			Where("consumed_at IS NULL").
			Where("expires_at > ?", now).
			Order("created_at DESC").
			First(&code).Error; err != nil {
			return err
		}

		if err := tx.Model(&authmodel.AdminVerifyCode{}).
			Where("id = ?", code.ID).
			Update("consumed_at", now).Error; err != nil {
			return fmt.Errorf("consume reset password code: %w", err)
		}

		if err := tx.Model(&authmodel.AdminUser{}).
			Where("id = ?", code.UserID).
			Updates(map[string]any{
				"password_hash":        passwordHash,
				"password_changed_at":  now,
				"need_change_password": false,
				"failed_login_count":   0,
				"lock_until":           nil,
				"updated_at":           now,
			}).Error; err != nil {
			return fmt.Errorf("update password: %w", err)
		}

		if err := tx.Model(&authmodel.AdminSession{}).
			Where("user_id = ?", code.UserID).
			Where("revoked_at IS NULL").
			Update("revoked_at", now).Error; err != nil {
			return fmt.Errorf("revoke sessions after password reset: %w", err)
		}

		return nil
	}); err != nil {
		return fmt.Errorf("reset password transaction: %w", err)
	}

	return nil
}

// ConsumeStepUpCode 校验并消费当前用户的 step-up 验证码。
func (r *Repository) ConsumeStepUpCode(ctx context.Context, userID int64, codeHash string, now time.Time) error {
	if err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var code authmodel.AdminVerifyCode
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ?", userID).
			Where("scene = ?", verifySceneStepUp).
			Where("code_hash = ?", codeHash).
			Where("consumed_at IS NULL").
			Where("expires_at > ?", now).
			Order("created_at DESC").
			First(&code).Error; err != nil {
			return err
		}

		if err := tx.Model(&authmodel.AdminVerifyCode{}).
			Where("id = ?", code.ID).
			Update("consumed_at", now).Error; err != nil {
			return fmt.Errorf("consume step-up code: %w", err)
		}

		return nil
	}); err != nil {
		return fmt.Errorf("consume step-up code transaction: %w", err)
	}

	return nil
}

// FindActiveSessionByTokenHash 按令牌摘要查询有效会话和其归属账号。
func (r *Repository) FindActiveSessionByTokenHash(ctx context.Context, tokenHash string, now time.Time) (Session, error) {
	var record authmodel.AdminSession
	if err := r.db.WithContext(ctx).
		Model(&authmodel.AdminSession{}).
		Where("token_hash = ?", tokenHash).
		Where("revoked_at IS NULL").
		Where("expires_at > ?", now).
		First(&record).Error; err != nil {
		return Session{}, fmt.Errorf("query active session: %w", err)
	}

	var user authmodel.AdminUser
	if err := r.db.WithContext(ctx).
		Model(&authmodel.AdminUser{}).
		Preload("Role").
		Where("id = ?", record.UserID).
		Where("status = ?", userStatusActive).
		First(&user).Error; err != nil {
		return Session{}, fmt.Errorf("query user for session: %w", err)
	}

	return Session{
		ID:        record.ID,
		User:      mapUser(user),
		ExpiresAt: record.ExpiresAt,
	}, nil
}

// TouchSession 更新会话最近访问时间。
func (r *Repository) TouchSession(ctx context.Context, sessionID int64, touchedAt time.Time) error {
	if err := r.db.WithContext(ctx).
		Model(&authmodel.AdminSession{}).
		Where("id = ?", sessionID).
		Update("last_seen_at", touchedAt).Error; err != nil {
		return fmt.Errorf("touch session: %w", err)
	}

	return nil
}

// RevokeSessionByTokenHash 撤销当前 Bearer Token 对应的会话。
func (r *Repository) RevokeSessionByTokenHash(ctx context.Context, tokenHash string, revokedAt time.Time) error {
	if err := r.db.WithContext(ctx).
		Model(&authmodel.AdminSession{}).
		Where("token_hash = ?", tokenHash).
		Where("revoked_at IS NULL").
		Update("revoked_at", revokedAt).Error; err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}

	return nil
}

// mapUser 把持久化模型转换为服务层用户结构。
func mapUser(user authmodel.AdminUser) User {
	modules := append([]string(nil), user.Role.Modules...)
	return User{
		ID:                 user.ID,
		Username:           user.Username,
		Email:              user.Email,
		DisplayName:        user.DisplayName,
		NeedChangePassword: user.NeedChangePassword,
		Role: Role{
			ID:       user.Role.ID,
			RoleCode: user.Role.RoleCode,
			RoleName: user.Role.RoleName,
			Modules:  modules,
		},
	}
}
