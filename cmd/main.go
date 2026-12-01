package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"blogsys/internal/config"
	"blogsys/internal/platforms/database"
)

var Logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
	Level: slog.LevelDebug,
}))

func main() {

	slog.SetDefault(Logger)
	// 各项初始化

	// 配置读取初始化
	if err := config.InitConf(); err != nil {
		Logger.Error("init config failed,err:")
		fmt.Println(err)
		return
	}
	// 数据库连接初始化
	if err := database.InitDB(); err != nil {
		Logger.Error("init Database failed,err:")
		fmt.Println(err)
		return
	}
	// redis连接初始化
	if err := database.InitRedis(); err != nil {
		Logger.Error("init redis failed,err:")
		fmt.Println(err)
		return
	}
	// 创建一个默认的gin路由
	r := gin.Default()

	// 测试
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	// 启动服务
	r.Run() // 端口默认是8080

}
