package websocket

import (
	"sync"
	"time"
	"github.com/gin-gonic/gin"
	"tcloud_server/config"
)

// InitFromGlobalConfig 从全局配置初始化WebSocket管理器
func InitFromGlobalConfig() {
	cfg := config.AppConfig
	if cfg == nil {
		// 如果全局配置未初始化，使用默认配置
		Init(nil)
		return
	}
	
	// 从全局配置创建WebSocket配置
	wsConfig := &Config{
		ReadBufferSize:  cfg.WebSocket.ReadBufferSize,
		WriteBufferSize: cfg.WebSocket.WriteBufferSize,
		WriteWait:       time.Duration(cfg.WebSocket.WriteWait) * time.Second,
		PongWait:        time.Duration(cfg.WebSocket.PongWait) * time.Second,
		PingPeriod:      time.Duration(cfg.WebSocket.PingPeriod) * time.Second,
		MaxMessageSize:  int64(cfg.WebSocket.MaxMessageSize * 1024), // 转换KB为字节
	}
	
	Init(wsConfig)
}

var (
	// managerInstance WebSocket管理器单例实例
	managerInstance *Manager
	// once 确保只初始化一次
	once sync.Once
)

// Init 初始化WebSocket管理器
// config WebSocket配置，如果为nil则使用默认配置
func Init(config *Config) {
	once.Do(func() {
		if config == nil {
			defaultConfig := DefaultConfig()
			config = &defaultConfig
		}
		managerInstance = NewManager(*config)
		// 启动管理器
		managerInstance.Run()
	})
}

// GetInstance 获取WebSocket管理器单例
// 如果还未初始化，会使用默认配置进行初始化
func GetInstance() *Manager {
	if managerInstance == nil {
		// 如果没有初始化，使用默认配置
		Init(nil)
	}
	return managerInstance
}

// SetMessageHandler 设置消息处理器
func SetMessageHandler(handler func(*Client, []byte)) {
	GetInstance().SetMessageHandler(handler)
}

// SetConnectHandler 设置连接建立处理器
func SetConnectHandler(handler func(*Client)) {
	GetInstance().SetConnectHandler(handler)
}

// SetDisconnectHandler 设置连接关闭处理器
func SetDisconnectHandler(handler func(*Client)) {
	GetInstance().SetDisconnectHandler(handler)
}

// Broadcast 广播消息给所有客户端
func Broadcast(message []byte) {
	GetInstance().Broadcast(message)
}

// BroadcastJSON 广播JSON消息给所有客户端
func BroadcastJSON(data interface{}) error {
	return GetInstance().BroadcastJSON(data)
}

// GetClientCount 获取客户端连接数量
func GetClientCount() int {
	return GetInstance().GetClientCount()
}

// ServeWs 处理WebSocket连接的Gin处理函数
func ServeWs(c *gin.Context) {
	GetInstance().ServeWs(c)
}