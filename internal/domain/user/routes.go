package user

import "github.com/gin-gonic/gin"

func RegisterRoutes(handler *Handler) func(*gin.RouterGroup) {
	return func(rg *gin.RouterGroup) {
		auth := rg.Group("/auth")
		{
			auth.POST("/register", handler.Register)
		}
	}
}
