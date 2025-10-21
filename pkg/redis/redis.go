package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// Config Redis配置结构体
type Config struct {
	Addr     string `json:"addr" yaml:"addr"`
	Password string `json:"password" yaml:"password"`
	DB       int    `json:"db" yaml:"db"`
	// 连接池配置
	MaxIdle     int           `json:"max_idle" yaml:"max_idle"`
	MaxActive   int           `json:"max_active" yaml:"max_active"`
	IdleTimeout time.Duration `json:"idle_timeout" yaml:"idle_timeout"`
}

// Client Redis客户端封装
type Client struct {
	client *redis.Client
	ctx    context.Context
}

// NewClient 创建新的Redis客户端
func NewClient(config Config) (*Client, error) {
	// 创建redis客户端选项
	opts := &redis.Options{
		Addr:     config.Addr,
		Password: config.Password, // 密码为空则不进行认证
		DB:       config.DB,
	}

	// 设置连接池参数
	if config.MaxIdle > 0 {
		opts.MinIdleConns = config.MaxIdle
	}
	if config.MaxActive > 0 {
		opts.PoolSize = config.MaxActive
	}
	if config.IdleTimeout > 0 {
		opts.IdleTimeout = config.IdleTimeout
	}

	// 创建客户端
	client := redis.NewClient(opts)
	ctx := context.Background()

	// 测试连接
	pong, err := client.Ping(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	// 打印连接信息
	fmt.Printf("redis connected successfully: %s\n", pong)

	return &Client{
		client: client,
		ctx:    ctx,
	}, nil
}

// Close 关闭Redis连接
func (c *Client) Close() error {
	return c.client.Close()
}

// Get 获取值
func (c *Client) Get(key string) (string, error) {
	val, err := c.client.Get(c.ctx, key).Result()
	if err == redis.Nil {
		return "", nil // 键不存在
	} else if err != nil {
		return "", fmt.Errorf("failed to get key %s: %w", key, err)
	}
	return val, nil
}

// Set 设置键值对，带过期时间
func (c *Client) Set(key string, value interface{}, expiration time.Duration) error {
	err := c.client.Set(c.ctx, key, value, expiration).Err()
	if err != nil {
		return fmt.Errorf("failed to set key %s: %w", key, err)
	}
	return nil
}

// Delete 删除键
func (c *Client) Delete(key string) error {
	err := c.client.Del(c.ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to delete key %s: %w", key, err)
	}
	return nil
}

// Exists 检查键是否存在
func (c *Client) Exists(key string) (bool, error) {
	result, err := c.client.Exists(c.ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check existence of key %s: %w", key, err)
	}
	return result > 0, nil
}

// SetNX 如果键不存在则设置
func (c *Client) SetNX(key string, value interface{}, expiration time.Duration) (bool, error) {
	set, err := c.client.SetNX(c.ctx, key, value, expiration).Result()
	if err != nil {
		return false, fmt.Errorf("failed to setNX key %s: %w", key, err)
	}
	return set, nil
}

// GetClient 获取原始的redis.Client实例
func (c *Client) GetClient() *redis.Client {
	return c.client
}

// GetContext 获取上下文
func (c *Client) GetContext() context.Context {
	return c.ctx
}