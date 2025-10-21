package httpclient

import (
	"crypto/tls"
	"net/http"
	"time"

	"github.com/go-resty/resty/v2"
)

// Config HTTP客户端配置结构体
type Config struct {
	Timeout        time.Duration `json:"timeout" yaml:"timeout"`        // 请求超时时间（秒）
	RetryCount     int           `json:"retry_count" yaml:"retry_count"` // 重试次数
	RetryWaitTime  time.Duration `json:"retry_wait_time" yaml:"retry_wait_time"` // 重试等待时间（秒）
	RetryMaxWaitTime time.Duration `json:"retry_max_wait_time" yaml:"retry_max_wait_time"` // 最大重试等待时间（秒）
	MaxIdleConns   int           `json:"max_idle_conns" yaml:"max_idle_conns"` // 最大空闲连接数
	IdleConnTimeout time.Duration `json:"idle_conn_timeout" yaml:"idle_conn_timeout"` // 空闲连接超时时间（秒）
	TLSInsecureSkipVerify bool    `json:"tls_insecure_skip_verify" yaml:"tls_insecure_skip_verify"` // 是否跳过TLS验证
}

// Client HTTP客户端封装
type Client struct {
	client *resty.Client
	config Config
}

// NewClient 创建新的HTTP客户端
func NewClient(config Config) (*Client, error) {
	// 创建resty客户端
	client := resty.New()

	// 设置超时时间
	if config.Timeout > 0 {
		client.SetTimeout(config.Timeout * time.Second)
	} else {
		client.SetTimeout(30 * time.Second) // 默认30秒
	}

	// 设置重试
	if config.RetryCount > 0 {
		client.SetRetryCount(config.RetryCount)
	}

	if config.RetryWaitTime > 0 {
		client.SetRetryWaitTime(config.RetryWaitTime * time.Second)
	}

	if config.RetryMaxWaitTime > 0 {
		client.SetRetryMaxWaitTime(config.RetryMaxWaitTime * time.Second)
	}

	// 设置连接池和超时
	client.SetTransport(&http.Transport{
		MaxIdleConns:        config.MaxIdleConns,
		MaxIdleConnsPerHost: config.MaxIdleConns,
		IdleConnTimeout:     config.IdleConnTimeout * time.Second,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: config.TLSInsecureSkipVerify,
		},
	})

	// 设置默认头部
	client.SetHeader("Content-Type", "application/json")
	client.SetHeader("Accept", "application/json")

	// 设置错误重试条件
	client.AddRetryCondition(func(r *resty.Response, err error) bool {
		return err != nil || r.StatusCode() >= 500
	})

	return &Client{
		client: client,
		config: config,
	}, nil
}

// GetClient 获取原始的resty.Client实例，供外部直接使用
func (c *Client) GetClient() *resty.Client {
	return c.client
}

// Close 关闭客户端连接池
func (c *Client) Close() error {
	// resty客户端不需要显式关闭，连接池会由Go的GC管理
	return nil
}