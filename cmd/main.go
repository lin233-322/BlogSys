package main

import (
	"log"
	"log/slog"
	"os"
	"time"

	"blogsys/internal/auth"
	"blogsys/internal/config"
	"blogsys/internal/domain/user"
	"blogsys/internal/middleware"
	"blogsys/internal/platforms/database"
	"blogsys/internal/router"
)

func main() {

	// 各项初始化

	// 日志初始化
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	// 配置读取初始化
	if err := config.InitConf(); err != nil {
		slog.Error("init config failed", "err:", err)
		return
	}
	slog.Info("init slog success")
	// 数据库连接初始化
	if err := database.InitDB(); err != nil {
		slog.Error("init database failed", "err:", err)
		return
	}
	slog.Info("init database success")
	// 获取数据库连接池对象
	sqlDB, err := database.Db.DB()
	if err != nil {
		slog.Error("get database connection pool failed", "error", err)
		return
	}
	// 建一个user表
	if err := database.Db.AutoMigrate(&user.User{}); err != nil {
		slog.Error("auto migrate failed", "error", err)
		return
	}
	// 延迟退出处理
	defer func() {
		if err := sqlDB.Close(); err != nil {
			slog.Error("close database connection pool failed", "error", err)
		}
	}()
	// redis连接初始化
	redisClient, err := database.InitRedis()
	if err != nil {
		slog.Error("init redis failed", "error", err)
		return
	}
	slog.Info("init redis success")
	defer func() {
		if err := redisClient.Close(); err != nil {
			slog.Error("close redis client failed", "error", err)
		}
	}()

	//  创建 JWT Manager
	tokenManager, err := auth.NewManager(
		config.Cfg.Secret,
		"blog-api",
		2*time.Hour,
	)
	if err != nil {
		log.Fatal(err)
	}

	// User 模块组装依赖
	userRepo := user.NewRepository(database.Db)
	userService := user.NewService(userRepo, tokenManager)
	userHandler := user.NewHandler(userService)

	// 创建authMiddleware
	authMiddleware := middleware.Auth(tokenManager)
	// 注册所有路由模块
	r := router.SetupRouter(
		user.RegisterRoutes(userHandler, authMiddleware),
	)

	// 启动服务,端口默认是8080
	if err := r.Run(); err != nil {
		log.Fatal(err)
	}

}
