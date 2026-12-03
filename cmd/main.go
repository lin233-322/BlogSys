package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"

	"blogsys/internal/config"
	"blogsys/internal/platforms/database"
	"blogsys/internal/router"
)

func main() {

	// 各项初始化
	// 日志初始化
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	if err := run(); err != nil {
		slog.Error("init fialed", "error:", err)
		os.Exit(1)
	}
	// 路由初始化
	r := router.SetupRouter()

	// 启动服务,端口默认是8080
	if err := r.Run(); err != nil {
		log.Fatal(err)
	}

}

func run() error {
	// 配置读取初始化
	if err := config.InitConf(); err != nil {
		return fmt.Errorf("init config failed,err:", err)
	}
	// 数据库连接初始化
	if err := database.InitDB(); err != nil {
		return fmt.Errorf("init database failed,err:", err)
	}
	// redis连接初始化
	if err := database.InitRedis(); err != nil {
		return fmt.Errorf("init redis failed,err:", err)
	}
	return nil
}
