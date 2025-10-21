package middleware

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"runtime/debug"
	"time"
	"tcloud_server/pkg/logger"
	"tcloud_server/pkg/utils"
	"go.uber.org/zap"
)

// LoggerMiddleware 日志中间件
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 开始时间
		startTime := time.Now()
		
		// 处理请求
		c.Next()
		
		// 结束时间
		endTime := time.Now()
		// 执行时间
		latencyTime := endTime.Sub(startTime)
		// 请求方式
		reqMethod := c.Request.Method
		// 请求路由
		reqUri := c.Request.RequestURI
		// 状态码
		statusCode := c.Writer.Status()
		// 请求IP
		clientIP := c.ClientIP()
		
		// 日志格式
		gin.DefaultWriter.Write([]byte(
			"[GIN] " + endTime.Format("2006/01/02 - 15:04:05") + " | " +
			clientIP + " | " +
			reqMethod + " | " +
			reqUri + " | " +
			latencyTime.String() + " | " +
			getStatusCodeColor(statusCode) + " | " +
			getStatusCodeMessage(statusCode) + "\n",
		))
	}
}

// CORSMiddleware 跨域中间件
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Header("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		
		c.Next()
	}
}

// getStatusCodeColor 获取状态码颜色
func getStatusCodeColor(code int) string {
	switch {
	case code >= 200 && code < 300:
		return "[200]"
	case code >= 300 && code < 400:
		return "[300]"
	case code >= 400 && code < 500:
		return "[400]"
	default:
		return "[500]"
	}
}

// getStatusCodeMessage 获取状态码消息
func getStatusCodeMessage(code int) string {
	switch code {
	case http.StatusOK:
		return "OK"
	case http.StatusCreated:
		return "Created"
	case http.StatusAccepted:
		return "Accepted"
	case http.StatusNoContent:
		return "No Content"
	case http.StatusBadRequest:
		return "Bad Request"
	case http.StatusUnauthorized:
		return "Unauthorized"
	case http.StatusForbidden:
		return "Forbidden"
	case http.StatusNotFound:
		return "Not Found"
	case http.StatusInternalServerError:
		return "Internal Server Error"
	default:
		return "Unknown"
	}
}

// RecoveryMiddleware 自定义的panic恢复中间件
// 捕获HTTP请求过程中的panic，记录日志，并返回适当的错误响应
func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 使用defer + recover捕获panic
		defer func() {
			if err := recover(); err != nil {
				// 获取堆栈信息
				stack := string(debug.Stack())
				
				// 记录详细的panic日志
				logger.Error("HTTP请求发生panic",
					zap.Any("panic", err),
					zap.String("stack_trace", stack),
					zap.String("client_ip", c.ClientIP()),
					zap.String("method", c.Request.Method),
					zap.String("path", c.Request.URL.Path),
					zap.String("user_agent", c.Request.UserAgent()),
				)
				
				// 返回500错误响应
				utils.ErrorResponse(c, http.StatusInternalServerError, "服务器内部错误")
				
				// 终止后续中间件和处理函数的执行
				c.Abort()
			}
		}()
		
		// 继续处理请求
		c.Next()
	}
}