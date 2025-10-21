package logger

import (
	"bytes"
	"io"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// GinLoggerMiddleware 创建Gin日志中间件
func GinLoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 开始时间
		startTime := time.Now()
		
		// 记录请求体（如果需要）
		var requestBody []byte
		if c.Request.Body != nil {
			requestBody, _ = io.ReadAll(c.Request.Body)
			// 重置请求体，因为我们读取了一次
			c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
		}
		
		// 创建响应体记录器
		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw
		
		// 处理请求
		c.Next()
		
		// 结束时间
		endTime := time.Now()
		// 执行时间
		latency := endTime.Sub(startTime)
		
		// 日志字段
		fields := []zap.Field{
			zap.String("client_ip", c.ClientIP()),
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status_code", c.Writer.Status()),
			zap.Duration("latency", latency),
			zap.String("user_agent", c.Request.UserAgent()),
		}
		
		// 根据状态码记录不同级别的日志
		statusCode := c.Writer.Status()
		switch {
		case statusCode >= 500:
			Error("HTTP Request Error", append(fields, 
				zap.String("error", c.Errors.String()),
				zap.String("request_body", string(requestBody)),
				zap.String("response_body", blw.body.String()),
			)...)
		case statusCode >= 400:
			Warn("HTTP Request Warning", append(fields, 
				zap.String("request_body", string(requestBody)),
			)...)
		default:
			Info("HTTP Request", fields...)
		}
	}
}

// bodyLogWriter 用于记录响应体
type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

// Write 写入响应体并记录
func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// WriteString 写入响应体（字符串）并记录
func (w bodyLogWriter) WriteString(s string) (int, error) {
	w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}