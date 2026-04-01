package bootstrap

import (
	"context"
	"fmt"

	"super_admin/internal/config"
	"super_admin/internal/platform/database"
	"super_admin/internal/platform/logging"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// App 聚合服务启动阶段需要的基础依赖。
type App struct {
	// Config 保存启动后生效的运行时配置快照。
	Config config.Config
	// Logger 保存全局结构化日志实例。
	Logger *zap.Logger
	// DB 保存共享 GORM 数据库实例，未启用数据库时可为空。
	DB *gorm.DB
}

// Build 统一装配配置、日志与数据库连接，避免入口层散落初始化逻辑。
func Build() (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	logger, err := logging.New(cfg.Log)
	if err != nil {
		return nil, fmt.Errorf("init logger: %w", err)
	}
	logging.SetGlobal(logger)

	db, err := database.Open(cfg.Database, logger)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if cfg.Database.AutoMigrate {
		if err := database.Migrate(context.Background(), db, logger); err != nil {
			if db != nil {
				sqlDB, sqlErr := db.DB()
				if sqlErr == nil {
					_ = sqlDB.Close()
				}
			}
			return nil, fmt.Errorf("migrate database: %w", err)
		}
	}

	return &App{
		Config: cfg,
		Logger: logger,
		DB:     db,
	}, nil
}
