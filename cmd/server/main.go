package main

import (
	"fmt"
	"os"

	"super_admin/internal/bootstrap"
	"super_admin/internal/http"

	"go.uber.org/zap"
)

// main 负责装配应用依赖并启动 HTTP 服务。
func main() {
	// 启动阶段统一装配基础依赖，业务逻辑全部下沉到 internal。
	app, err := bootstrap.Build()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "bootstrap failed: %v\n", err)
		os.Exit(1)
	}

	if app.DB != nil {
		sqlDB, err := app.DB.DB()
		if err == nil {
			defer sqlDB.Close()
		}
	}
	// 进程退出前刷新日志缓冲区，尽量避免丢日志。
	defer func() {
		_ = app.Logger.Sync()
	}()

	router := http.NewRouter(app)

	app.Logger.Info("operator portal server listening", zap.String("address", app.Config.Address()))
	if err := router.Run(app.Config.Address()); err != nil {
		app.Logger.Error("server exited", zap.Error(err))
		os.Exit(1)
	}
}
