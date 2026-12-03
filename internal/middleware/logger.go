package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger 日志中间件
func Logger() gin.HandlerFunc {

	return func(c *gin.Context) {
		// 记录请求开始时间
		start := time.Now()
		// 执行后续中间件和handler
		c.Next()
		//计算请求耗时
		latency := time.Since(start)
		// 获取请求信息
		status := c.Writer.Status()
		method := c.Request.Method
		path := c.Request.URL.Path
		clientIP := c.ClientIP()
		// 结构化记录日志
		slog.Info("HTTP request",
			"status", status,
			"method", method,
			"path", path,
			"client_ip", clientIP,
			"latency", latency.String(),
		)
	}
}
