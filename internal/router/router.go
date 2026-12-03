package router

import (
	"blogsys/internal/middleware"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	// 创建一个gin引擎，因为要自己设计中间件和日志记录
	// 所以用new的形式
	r := gin.New()

	// 注册全局中间件，日志记录
	r.Use(
		middleware.Logger(),
		middleware.Recovery(),
	)

	// 路由分组
	api := r.Group("/api/v1")
	//健康检查
	health := api.Group("/health")
	{
		health.GET("", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status": "ok",
			})
		})
	}

	return r
}
