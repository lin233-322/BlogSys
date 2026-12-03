package middleware

import (
	"blogsys/internal/response"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

func Recovery() gin.HandlerFunc {

	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 记录异常和调用栈
				slog.Error("HTTP panic recovered",
					"error", err,
					"path", c.Request.URL.Path,
					"method", c.Request.Method,
					"stack", string(debug.Stack()),
				)

				// 如果响应还没有写入，返回统一错误
				if !c.Writer.Written() {
					response.Fail(
						c,
						http.StatusInternalServerError,
						response.CodeInternalError,
						response.CodeMsg[response.CodeInternalError],
					)
				}
				// 禁止后续调用
				c.Abort()
			}
		}()
		// 执行后续处理
		c.Next()
	}
}
