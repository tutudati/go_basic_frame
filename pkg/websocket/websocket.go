package websocket

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"tcloud_server/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

// Config WebSocket配置

type Config struct {
	// 读取缓冲区大小
	ReadBufferSize int
	// 写入缓冲区大小
	WriteBufferSize int
	// 写入超时
	WriteWait time.Duration
	// 读取超时
	PongWait time.Duration
	// 心跳间隔
	PingPeriod time.Duration
	// 最大消息大小
	MaxMessageSize int64
}

// DefaultConfig 默认配置
func DefaultConfig() Config {
	return Config{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		WriteWait:       10 * time.Second,
		PongWait:        60 * time.Second,
		PingPeriod:      30 * time.Second,
		MaxMessageSize:  10 * 1024 * 1024, // 10MB
	}
}

// Client WebSocket客户端连接

type Client struct {
	// 连接管理器
	manager *Manager
	// WebSocket连接
	conn *websocket.Conn
	// 发送消息的通道
	send chan []byte
	// 客户端ID
	ID string
	// 用户信息（可选）
	UserInfo map[string]interface{}
	// 连接上下文
	ctx context.Context
	// 取消上下文
	cancel context.CancelFunc
	// 互斥锁
	mutex sync.Mutex
}

// Manager WebSocket连接管理器

type Manager struct {
	// 配置
	config Config
	// 升级器
	upgrader websocket.Upgrader
	// 所有客户端连接
	clients map[*Client]bool
	// 注册通道
	register chan *Client
	// 注销通道
	unregister chan *Client
	// 广播消息通道
	broadcast chan []byte
	// 互斥锁
	mutex sync.RWMutex
	// 消息处理器
	messageHandler func(*Client, []byte)
	// 连接建立处理器
	connectHandler func(*Client)
	// 连接关闭处理器
	disconnectHandler func(*Client)
}

// NewManager 创建WebSocket管理器
func NewManager(config Config) *Manager {
	// 如果配置为0，使用默认值
	if config.ReadBufferSize == 0 {
		config = DefaultConfig()
	}

	upgrader := websocket.Upgrader{
		ReadBufferSize:  config.ReadBufferSize,
		WriteBufferSize: config.WriteBufferSize,
		// 允许所有CORS请求
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	return &Manager{
		config:     config,
		upgrader:   upgrader,
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan []byte),
		mutex:      sync.RWMutex{},
		messageHandler: func(client *Client, message []byte) {
			// 默认消息处理器
			logger.Info("Received message from client",
				zap.String("client_id", client.ID),
				zap.String("message", string(message)),
			)
		},
		connectHandler: func(client *Client) {
			// 默认连接建立处理器
			logger.Info("Client connected",
				zap.String("client_id", client.ID),
			)
		},
		disconnectHandler: func(client *Client) {
			// 默认连接关闭处理器
			logger.Info("Client disconnected",
				zap.String("client_id", client.ID),
			)
		},
	}
}

// SetMessageHandler 设置消息处理器
func (m *Manager) SetMessageHandler(handler func(*Client, []byte)) {
	m.messageHandler = handler
}

// SetConnectHandler 设置连接建立处理器
func (m *Manager) SetConnectHandler(handler func(*Client)) {
	m.connectHandler = handler
}

// SetDisconnectHandler 设置连接关闭处理器
func (m *Manager) SetDisconnectHandler(handler func(*Client)) {
	m.disconnectHandler = handler
}

// Run 启动WebSocket管理器
func (m *Manager) Run() {
	go func() {
		for {
			select {
			case client := <-m.register:
				m.mutex.Lock()
				m.clients[client] = true
				m.mutex.Unlock()
				// 调用连接建立处理器
				m.connectHandler(client)

			case client := <-m.unregister:
				m.mutex.Lock()
				if _, ok := m.clients[client]; ok {
					delete(m.clients, client)
					close(client.send)
				}
				m.mutex.Unlock()
				// 调用连接关闭处理器
				m.disconnectHandler(client)

			case message := <-m.broadcast:
				m.mutex.RLock()
				for client := range m.clients {
					select {
					case client.send <- message:
					default:
						close(client.send)
						m.mutex.RUnlock()
						m.mutex.Lock()
						delete(m.clients, client)
						m.mutex.Unlock()
						m.mutex.RLock()
					}
				}
				m.mutex.RUnlock()
			}
		}
	}()
}

// ServeWs 处理WebSocket连接
func (m *Manager) ServeWs(c *gin.Context) {
	// 升级HTTP连接为WebSocket
	conn, err := m.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		logger.Error("Failed to upgrade connection to WebSocket", zap.Error(err))
		return
	}

	// 创建客户端上下文
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 创建客户端实例
	client := &Client{
		manager:  m,
		conn:     conn,
		send:     make(chan []byte, 256),
		ID:       generateClientID(),
		UserInfo: make(map[string]interface{}),
		ctx:      ctx,
		cancel:   cancel,
		mutex:    sync.Mutex{},
	}

	// 设置连接参数
	client.conn.SetReadLimit(m.config.MaxMessageSize)
	client.conn.SetReadDeadline(time.Now().Add(m.config.PongWait))
	client.conn.SetPongHandler(func(string) error {
		client.conn.SetReadDeadline(time.Now().Add(m.config.PongWait))
		return nil
	})

	// 注册客户端
	m.register <- client

	// 启动读写协程
	go client.writePump()
	go client.readPump()
}

// Broadcast 广播消息给所有客户端
func (m *Manager) Broadcast(message []byte) {
	m.broadcast <- message
}

// BroadcastJSON 广播JSON消息给所有客户端
func (m *Manager) BroadcastJSON(data interface{}) error {
	message, err := json.Marshal(data)
	if err != nil {
		return err
	}
	m.Broadcast(message)
	return nil
}

// GetClientCount 获取客户端连接数量
func (m *Manager) GetClientCount() int {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return len(m.clients)
}

// readPump 读取客户端消息
func (c *Client) readPump() {
	defer func() {
		c.manager.unregister <- c
		c.conn.Close()
		c.cancel()
	}()

	for {
		select {
		case <-c.ctx.Done():
			return
		default:
			_, message, err := c.conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					logger.Error("WebSocket read error",
						zap.Error(err),
						zap.String("client_id", c.ID),
					)
				}
				break
			}
			// 处理接收到的消息
			c.manager.messageHandler(c, message)
		}
	}
}

// writePump 向客户端发送消息
func (c *Client) writePump() {
	ticker := time.NewTicker(c.manager.config.PingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(c.manager.config.WriteWait))
			if !ok {
				// 通道已关闭
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// 将队列中的其他消息一并发送
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte("\n"))
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(c.manager.config.WriteWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}

		case <-c.ctx.Done():
			return
		}
	}
}

// Send 发送消息给客户端
func (c *Client) Send(message []byte) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	select {
	case c.send <- message:
		return nil
	default:
		return websocket.ErrCloseSent
	}
}

// SendJSON 发送JSON消息给客户端
func (c *Client) SendJSON(data interface{}) error {
	message, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return c.Send(message)
}

// Close 关闭客户端连接
func (c *Client) Close() error {
	c.cancel()
	return c.conn.Close()
}

// generateClientID 生成客户端ID
func generateClientID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

// randomString 生成随机字符串
func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
		time.Sleep(time.Nanosecond)
	}
	return string(b)
}

// Start 启动独立的WebSocket服务器
// 如果addr为空，则从全局配置读取
// 如果config为空，则从全局配置初始化WebSocket管理器
func Start(ctx context.Context, addr string, config *Config) error {
	// 初始化WebSocket管理器
	if config == nil {
		InitFromGlobalConfig()
	} else {
		Init(config)
	}

	// 如果地址为空，使用默认地址
	if addr == "" {
		// 默认地址
		addr = "0.0.0.0:8081"
	}

	// 创建Gin路由
	router := gin.Default()

	// 添加WebSocket路由
	router.GET("/ws", ServeWs)

	// 添加健康检查路由
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":       "ok",
			"client_count": GetClientCount(),
			"timestamp":    time.Now().Format(time.RFC3339),
		})
	})

	// 创建HTTP服务器
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	// 启动服务器
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("WebSocket服务器启动失败", zap.Error(err))
		}
	}()

	logger.Info("独立WebSocket服务器启动成功", zap.String("address", addr))

	// 等待上下文取消信号
	<-ctx.Done()

	logger.Info("正在关闭WebSocket服务器...")

	// 优雅关闭服务器
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("WebSocket服务器关闭失败", zap.Error(err))
		return err
	}

	logger.Info("WebSocket服务器已优雅关闭")
	return nil
}
