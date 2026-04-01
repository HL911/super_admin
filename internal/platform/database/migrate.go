package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"super_admin/internal/modules"
	authmodel "super_admin/internal/modules/auth/model"
)

// Migrate 使用 GORM 自动迁移后台认证核心表结构，并补齐初始化数据。
func Migrate(ctx context.Context, db *gorm.DB, logger *zap.Logger) error {
	if db == nil {
		return nil
	}

	if err := db.WithContext(ctx).AutoMigrate(
		&authmodel.AdminRole{},
		&authmodel.AdminUser{},
		&authmodel.AdminSession{},
		&authmodel.AdminVerifyCode{},
	); err != nil {
		return fmt.Errorf("auto migrate auth tables: %w", err)
	}

	if err := ensureIndexes(ctx, db); err != nil {
		return fmt.Errorf("ensure auth indexes: %w", err)
	}

	if err := seedAuthData(ctx, db); err != nil {
		return fmt.Errorf("seed auth data: %w", err)
	}

	logger.Info("database migration completed with gorm")
	return nil
}

// ensureIndexes 使用原生 SQL 补齐表达式索引和复合索引。
func ensureIndexes(ctx context.Context, db *gorm.DB) error {
	statements := []string{
		`CREATE UNIQUE INDEX IF NOT EXISTS uk_admin_users_username_lower ON admin_users (LOWER(username)) WHERE deleted_at IS NULL;`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uk_admin_users_email_lower ON admin_users (LOWER(email)) WHERE deleted_at IS NULL;`,
		`CREATE INDEX IF NOT EXISTS idx_admin_users_role_id ON admin_users (role_id);`,
		`CREATE INDEX IF NOT EXISTS idx_admin_users_lock_until ON admin_users (lock_until);`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uk_admin_roles_role_code ON admin_roles (role_code);`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uk_admin_sessions_token_hash ON admin_sessions (token_hash);`,
		`CREATE INDEX IF NOT EXISTS idx_admin_sessions_user_id ON admin_sessions (user_id);`,
		`CREATE INDEX IF NOT EXISTS idx_admin_sessions_expires_at ON admin_sessions (expires_at);`,
		`CREATE INDEX IF NOT EXISTS idx_admin_sessions_revoked_at ON admin_sessions (revoked_at);`,
		`CREATE INDEX IF NOT EXISTS idx_admin_verify_codes_user_scene_created_at ON admin_verify_codes (user_id, scene, created_at DESC);`,
		`CREATE INDEX IF NOT EXISTS idx_admin_verify_codes_email_scene_created_at ON admin_verify_codes (LOWER(email), scene, created_at DESC);`,
		`CREATE INDEX IF NOT EXISTS idx_admin_verify_codes_expires_at ON admin_verify_codes (expires_at);`,
	}

	for _, statement := range statements {
		if err := db.WithContext(ctx).Exec(statement).Error; err != nil {
			return err
		}
	}

	return nil
}

// seedAuthData 初始化联调用的默认角色和超级管理员账号。
func seedAuthData(ctx context.Context, db *gorm.DB) error {
	modules := seededModules()
	modulesJSON, err := json.Marshal(modules)
	if err != nil {
		return fmt.Errorf("marshal seeded modules: %w", err)
	}
	adminRole := authmodel.AdminRole{
		RoleCode: "super_admin",
		RoleName: "超级管理员",
		Modules:  modules,
		Status:   "active",
	}
	if err := db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "role_code"}},
			DoUpdates: clause.Assignments(map[string]any{
				"role_name":  adminRole.RoleName,
				"modules":    gorm.Expr("?::jsonb", string(modulesJSON)),
				"status":     adminRole.Status,
				"updated_at": gorm.Expr("NOW()"),
			}),
		}).
		Create(&adminRole).Error; err != nil {
		return err
	}

	var persistedRole authmodel.AdminRole
	if err := db.WithContext(ctx).
		Where("role_code = ?", adminRole.RoleCode).
		First(&persistedRole).Error; err != nil {
		return err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte("Admin@123456"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("generate admin password hash: %w", err)
	}

	adminUser := authmodel.AdminUser{
		Username:     "admin",
		Email:        "admin@example.com",
		PasswordHash: string(passwordHash),
		DisplayName:  "超级管理员",
		RoleID:       persistedRole.ID,
		Status:       "active",
	}
	var persistedUser authmodel.AdminUser
	err = db.WithContext(ctx).
		Where("LOWER(email) = LOWER(?)", adminUser.Email).
		First(&persistedUser).Error
	switch {
	case err == nil:
		if err := db.WithContext(ctx).
			Model(&authmodel.AdminUser{}).
			Where("id = ?", persistedUser.ID).
			Updates(map[string]any{
				"username":      adminUser.Username,
				"password_hash": adminUser.PasswordHash,
				"display_name":  adminUser.DisplayName,
				"role_id":       adminUser.RoleID,
				"status":        adminUser.Status,
				"updated_at":    gorm.Expr("NOW()"),
			}).Error; err != nil {
			return err
		}
	case errors.Is(err, gorm.ErrRecordNotFound):
		if err := db.WithContext(ctx).Create(&adminUser).Error; err != nil {
			return err
		}
	default:
		return err
	}

	if strings.TrimSpace(adminUser.Username) == "" || strings.Contains(adminUser.Username, "@") {
		return fmt.Errorf("seeded admin username is invalid")
	}

	return nil
}

// seededModules 返回默认超级管理员拥有的模块编码列表。
func seededModules() []string {
	catalog := modules.Catalog()
	results := make([]string, 0, len(catalog))
	for _, item := range catalog {
		if item.Key == "auth" {
			continue
		}
		results = append(results, item.Key)
	}

	return results
}
