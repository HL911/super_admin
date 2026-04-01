package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"go.uber.org/zap"

	"super_admin/internal/config"
)

const pingTimeout = 2 * time.Second

// Open 负责初始化 GORM 数据库连接。
func Open(cfg config.DatabaseConfig, zapLogger *zap.Logger) (*gorm.DB, error) {
	if !cfg.Enabled {
		zapLogger.Info("database disabled")
		return nil, nil
	}

	if cfg.Driver == "" || cfg.DSN == "" {
		return nil, errors.New("database enabled but DB_DRIVER or DB_DSN is empty")
	}

	dialector, err := buildDialector(cfg)
	if err != nil {
		return nil, err
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: false,
		Logger:                                   logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("gorm open: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql db from gorm: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	if cfg.PingOnStart {
		ctx, cancel := context.WithTimeout(context.Background(), pingTimeout)
		defer cancel()

		if err := sqlDB.PingContext(ctx); err != nil {
			_ = sqlDB.Close()
			return nil, fmt.Errorf("database ping: %w", err)
		}
	}

	zapLogger.Info(
		"database initialized",
		zap.String("driver", normalizeDriverName(cfg.Driver)),
		zap.Int("max_open_conns", cfg.MaxOpenConns),
		zap.Int("max_idle_conns", cfg.MaxIdleConns),
	)

	return db, nil
}

// Health 返回数据库连接池是否可用，供健康检查和运维页面复用。
func Health(ctx context.Context, db *gorm.DB) map[string]any {
	if db == nil {
		return map[string]any{
			"enabled": false,
			"status":  "disabled",
		}
	}

	sqlDB, err := db.DB()
	if err != nil {
		return map[string]any{
			"enabled": true,
			"status":  "down",
			"error":   err.Error(),
		}
	}

	if err := sqlDB.PingContext(ctx); err != nil {
		return map[string]any{
			"enabled": true,
			"status":  "down",
			"error":   err.Error(),
		}
	}

	stats := sqlDB.Stats()
	return map[string]any{
		"enabled":          true,
		"status":           "up",
		"open_connections": stats.OpenConnections,
		"in_use":           stats.InUse,
		"idle":             stats.Idle,
	}
}

// buildDialector 根据配置构造对应的 GORM 方言。
func buildDialector(cfg config.DatabaseConfig) (gorm.Dialector, error) {
	switch normalizeDriverName(cfg.Driver) {
	case "postgres":
		return postgres.Open(cfg.DSN), nil
	default:
		return nil, fmt.Errorf("unsupported gorm driver: %s", cfg.Driver)
	}
}

// normalizeDriverName 统一把 PostgreSQL 驱动别名映射为标准名。
func normalizeDriverName(driver string) string {
	switch driver {
	case "postgres", "pgsql", "pgx":
		return "postgres"
	default:
		return driver
	}
}
