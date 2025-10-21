package route

import (
	v1 "tcloud_server/internal/route/v1"
	"tcloud_server/pkg/logger"
	"tcloud_server/pkg/websocket"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RegisterRoutes 注册所有路由
func RegisterRoutes(router *gin.Engine) {
	logger.Info("开始注册API路由")

	// 健康检查路由
	router.GET("/health", HealthCheck)

	// WebSocket路由
	registerWebSocketRoutes(router)

	// API版本分组
	v1Api := router.Group("/route/v1")
	{
		// 注册各个模块的路由
		v1.RegisterUserRoutes(v1Api)
	}

	logger.Info("API路由注册完成")
}

// registerWebSocketRoutes 注册WebSocket相关路由
func registerWebSocketRoutes(router *gin.Engine) {
	// WebSocket连接端点
	router.GET("/ws", websocket.ServeWs)

	// WebSocket状态信息端点
	router.GET("/route/v1/ws/status", GetWebSocketStatus)

	logger.Info("WebSocket路由注册完成")
}

// GetWebSocketStatus 获取WebSocket连接状态信息
func GetWebSocketStatus(c *gin.Context) {
	clientCount := websocket.GetClientCount()
	logger.Debug("获取WebSocket状态信息",
		zap.Int("client_count", clientCount),
		zap.String("client_ip", c.ClientIP()),
	)
	c.JSON(200, gin.H{
		"status":       "ok",
		"client_count": clientCount,
		"message":      "WebSocket服务运行正常",
	})
}

// HealthCheck 健康检查接口
func HealthCheck(c *gin.Context) {
	logger.Debug("健康检查请求", zap.String("client_ip", c.ClientIP()))
	c.JSON(200, gin.H{
		"status":          "ok",
		"message":         "服务运行正常",
		"hot_reload_test": "代码热更新功能已启用 - 测试版本3",
		"timestamp":       time.Now().Format(time.RFC3339),
	})
}
