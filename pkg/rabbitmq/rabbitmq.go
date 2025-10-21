package rabbitmq

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/rabbitmq/amqp091-go"
	"tcloud_server/config"
	"tcloud_server/pkg/logger"
)

// RabbitMQ 服务结构体
type RabbitMQ struct {
	conn    *amqp091.Connection
	channel *amqp091.Channel
	mu      sync.RWMutex
	config  *RabbitMQConfig
}

// RabbitMQConfig RabbitMQ配置结构体
type RabbitMQConfig struct {
	Addr         string
	Port         int
	Username     string
	Password     string
	VirtualHost  string
	Timeout      time.Duration
	RetryCount   int
}

var (
	once     sync.Once
	instance *RabbitMQ
)

// Init 初始化RabbitMQ服务
func Init(cfg *RabbitMQConfig) error {
	var err error
	once.Do(func() {
		instance = &RabbitMQ{config: cfg}
		err = instance.connect()
	})
	return err
}

// InitFromGlobalConfig 从全局配置初始化RabbitMQ服务
func InitFromGlobalConfig() error {
	if config.AppConfig == nil {
		return fmt.Errorf("global config not initialized")
	}

	cfg := &RabbitMQConfig{
		Addr:        config.AppConfig.RabbitMQ.Addr,
		Port:        config.AppConfig.RabbitMQ.Port,
		Username:    config.AppConfig.RabbitMQ.Username,
		Password:    config.AppConfig.RabbitMQ.Password,
		VirtualHost: config.AppConfig.RabbitMQ.VirtualHost,
		Timeout:     time.Duration(config.AppConfig.RabbitMQ.Timeout) * time.Second,
		RetryCount:  config.AppConfig.RabbitMQ.RetryCount,
	}

	return Init(cfg)
}

// GetInstance 获取RabbitMQ服务实例
func GetInstance() *RabbitMQ {
	return instance
}

// GetInstanceOrError 获取RabbitMQ服务实例，如果未初始化则返回错误
func GetInstanceOrError() (*RabbitMQ, error) {
	if instance == nil {
		err := fmt.Errorf("RabbitMQ not initialized")
		logger.Error("RabbitMQ not initialized")
		return nil, err
	}
	return instance, nil
}

// IsInitialized 检查RabbitMQ是否已初始化
func IsInitialized() bool {
	return instance != nil
}

// connect 建立RabbitMQ连接
func (r *RabbitMQ) connect() error {
	for i := 0; i <= r.config.RetryCount; i++ {
		if i > 0 {
			time.Sleep(time.Second * time.Duration(i))
		}

		connStr := fmt.Sprintf("amqp://%s:%s@%s:%d/%s",
			r.config.Username,
			r.config.Password,
			r.config.Addr,
			r.config.Port,
			r.config.VirtualHost)

		ctx, cancel := context.WithTimeout(context.Background(), r.config.Timeout)
	defer cancel()

	// 修复DefaultDial调用方式
	conn, err := amqp091.DialConfig(connStr, amqp091.Config{
		Dial: func(network, addr string) (net.Conn, error) {
			dialer := &net.Dialer{Timeout: r.config.Timeout}
			return dialer.DialContext(ctx, network, addr)
		},
	})
		if err != nil {
			if i == r.config.RetryCount {
				return fmt.Errorf("failed to connect to rabbitmq after %d retries: %w", r.config.RetryCount, err)
			}
			continue
		}

		channel, err := conn.Channel()
		if err != nil {
			conn.Close()
			if i == r.config.RetryCount {
				return fmt.Errorf("failed to create channel after %d retries: %w", r.config.RetryCount, err)
			}
			continue
		}

		r.mu.Lock()
		r.conn = conn
		r.channel = channel
		r.mu.Unlock()

		// 启动连接监控协程
		go r.monitorConnection()

		return nil
	}

	return fmt.Errorf("unexpected error in rabbitmq connect")
}

// monitorConnection 监控连接状态
func (r *RabbitMQ) monitorConnection() {
	r.mu.RLock()
	conn := r.conn
	r.mu.RUnlock()

	if conn == nil {
		return
	}

	<-conn.NotifyClose(make(chan *amqp091.Error))

	// 连接关闭时尝试重连
	r.mu.Lock()
	r.conn = nil
	r.channel = nil
	r.mu.Unlock()

	// 尝试重连
	for {
		err := r.connect()
		if err == nil {
			return
		}
		time.Sleep(5 * time.Second)
	}
}

// Publish 发布消息
func (r *RabbitMQ) Publish(exchange, routingKey string, mandatory, immediate bool, msg amqp091.Publishing) error {
	r.mu.RLock()
	channel := r.channel
	r.mu.RUnlock()

	if channel == nil {
		return fmt.Errorf("rabbitmq channel not initialized")
	}

	return channel.Publish(exchange, routingKey, mandatory, immediate, msg)
}

// PublishJSON 发布JSON消息
func (r *RabbitMQ) PublishJSON(exchange, routingKey string, data []byte) error {
	msg := amqp091.Publishing{
		ContentType: "application/json",
		Body:        data,
		Timestamp:   time.Now(),
	}
	return r.Publish(exchange, routingKey, false, false, msg)
}

// Consume 消费消息
func (r *RabbitMQ) Consume(queue, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp091.Table) (<-chan amqp091.Delivery, error) {
	r.mu.RLock()
	channel := r.channel
	r.mu.RUnlock()

	if channel == nil {
		return nil, fmt.Errorf("rabbitmq channel not initialized")
	}

	return channel.Consume(queue, consumer, autoAck, exclusive, noLocal, noWait, args)
}

// DeclareQueue 声明队列
func (r *RabbitMQ) DeclareQueue(name string, durable, autoDelete, exclusive, noWait bool, args amqp091.Table) (amqp091.Queue, error) {
	r.mu.RLock()
	channel := r.channel
	r.mu.RUnlock()

	if channel == nil {
		return amqp091.Queue{}, fmt.Errorf("rabbitmq channel not initialized")
	}

	return channel.QueueDeclare(name, durable, autoDelete, exclusive, noWait, args)
}

// DeclareExchange 声明交换机
func (r *RabbitMQ) DeclareExchange(name, kind string, durable, autoDelete, internal, noWait bool, args amqp091.Table) error {
	r.mu.RLock()
	channel := r.channel
	r.mu.RUnlock()

	if channel == nil {
		return fmt.Errorf("rabbitmq channel not initialized")
	}

	return channel.ExchangeDeclare(name, kind, durable, autoDelete, internal, noWait, args)
}

// BindQueue 绑定队列到交换机
func (r *RabbitMQ) BindQueue(queue, routingKey, exchange string, noWait bool, args amqp091.Table) error {
	r.mu.RLock()
	channel := r.channel
	r.mu.RUnlock()

	if channel == nil {
		return fmt.Errorf("rabbitmq channel not initialized")
	}

	return channel.QueueBind(queue, routingKey, exchange, noWait, args)
}

// Close 关闭连接
func (r *RabbitMQ) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var err error
	if r.channel != nil {
		err = r.channel.Close()
		r.channel = nil
	}

	if r.conn != nil {
		connErr := r.conn.Close()
		r.conn = nil
		if connErr != nil && err == nil {
			err = connErr
		}
	}

	return err
}

// CloseInstance 关闭RabbitMQ实例
func CloseInstance() error {
	if instance != nil {
		return instance.Close()
	}
	return nil
}