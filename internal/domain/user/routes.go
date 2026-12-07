package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	handler *Handler,
	authMiddleware gin.HandlerFunc,
) func(*gin.RouterGroup) {
	return func(rg *gin.RouterGroup) {
		// 公开路由
		auth := rg.Group("/auth")
		{
			auth.POST("/register", handler.Register)
			auth.POST("/login", handler.Login)
		}
		// 需要认证的路由
		protected := rg.Group("/authed")
		protected.Use(authMiddleware)
		{
			protected.GET("/me", handler.GetProfile)
			protected.PATCH("/me", handler.UpdateProfile)
			protected.POST("/test", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{
					"message": "test is ok",
				})
			})
		}
	}
}
