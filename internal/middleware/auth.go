package middleware

import (
	"blogsys/internal/auth"
	"blogsys/internal/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// 定义用户id的context key
const ContextUserIDKey = "auth.ser_id"

// 定义auth中间件
func Auth(manager *auth.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取Authorization header,按照传入的string作为参数名
		authHeader := c.GetHeader("Authorization")
		// 如果没有提供token
		if authHeader == "" {
			response.Unauthorized(c, "未提供认证令牌")
			c.Abort()
			return
		}
		// 解析 Bearer Token
		parts := strings.Fields(authHeader)
		// 参数值分两部分，第一部分是固定的Bearer，第二部分是tokenstring
		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") {
			response.Unauthorized(c, "认证令牌格式错误")
			return
		}

		tokenString := parts[1]

		// 验证jwt
		userID, err := manager.ParseToken(tokenString)
		if err != nil {
			response.Unauthorized(c, "认证令牌无效或已过期")
			return
		}

		// 保存用户id到gin Context
		c.Set(ContextUserIDKey, userID)

		// 认证成功，放行请求
		c.Next()
	}
}

// unauthorized 统一处理认证失败
func unauthorized(c *gin.Context, message string) {
	c.Header("WWW-Authenticate", "Bearer")
	response.Fail(
		c,
		http.StatusUnauthorized,
		4010,
		message,
	)
	c.Abort()
}

// GetCurrentUserID 获取当前登录用户 ID
func GetCurrentUserID(c *gin.Context) (uint64, bool) {
	value, exists := c.Get(ContextUserIDKey)
	if !exists {
		return 0, false
	}

	userID, ok := value.(uint64)
	if !ok {
		return 0, false
	}

	return userID, true
}
