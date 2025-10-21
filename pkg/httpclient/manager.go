package httpclient

import (
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
)

var (
	instance *Client
	once     sync.Once
)

// Init 初始化HTTP客户端单例
func Init(config Config) error {
	var err error
	once.Do(func() {
		instance, err = NewClient(config)
	})
	return err
}

// GetInstance 获取HTTP客户端实例
func GetInstance() *Client {
	if instance == nil {
		// 如果没有初始化，使用默认配置
		_ = Init(Config{
			Timeout:          30 * time.Second,
			RetryCount:       3,
			RetryWaitTime:    1 * time.Second,
			RetryMaxWaitTime: 5 * time.Second,
			MaxIdleConns:     100,
			IdleConnTimeout:  90 * time.Second,
		})
	}
	return instance
}

// CloseInstance 关闭HTTP客户端实例
func CloseInstance() error {
	if instance != nil {
		return instance.Close()
	}
	return nil
}

// GetClient 获取原始的resty.Client实例，供外部直接使用
func GetClient() *resty.Client {
	return GetInstance().GetClient()
}
