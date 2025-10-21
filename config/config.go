package config

import (
	"fmt"
	"github.com/spf13/viper"
)

type Config struct {
	Server struct {
		Port                int      `mapstructure:"port"`
		Host                string   `mapstructure:"host"`
		GinMode             string   `mapstructure:"gin_mode"` // Gin框架运行模式: debug/release/test
		Timeout             int      `mapstructure:"timeout"`
		EnableHotReload     bool     `mapstructure:"enable_hot_reload"`      // 是否启用热更新
		HotReloadInterval   int      `mapstructure:"hot_reload_interval"`    // 热更新检查间隔（秒）
		EnableCodeHotReload bool     `mapstructure:"enable_code_hot_reload"` // 是否启用代码热更新
		CodeReloadDirs      []string `mapstructure:"code_reload_dirs"`       // 需要监控的代码目录
		CodeReloadExts      []string `mapstructure:"code_reload_exts"`       // 需要监控的文件扩展名
	} `mapstructure:"server"`
	Database struct {
		DSN string `mapstructure:"dsn"`
	} `mapstructure:"database"`
	MongoDB struct {
		Enabled  bool   `mapstructure:"enabled"`
		URI      string `mapstructure:"uri"`
		Host     string `mapstructure:"host"`
		Port     int    `mapstructure:"port"`
		Username string `mapstructure:"username"`
		Password string `mapstructure:"password"`
		Database string `mapstructure:"database"`
		Timeout  int    `mapstructure:"timeout"`
		PoolSize int    `mapstructure:"pool_size"`
	} `mapstructure:"mongodb"`
	Logger struct {
		Level      string `mapstructure:"level"`
		FilePath   string `mapstructure:"file_path"`
		MaxSize    int    `mapstructure:"max_size"`
		MaxAge     int    `mapstructure:"max_age"`
		MaxBackups int    `mapstructure:"max_backups"`
		Compress   bool   `mapstructure:"compress"`
	} `mapstructure:"logger"`
	Redis struct {
		Enabled     bool   `mapstructure:"enabled"`
		Addr        string `mapstructure:"addr"`
		Password    string `mapstructure:"password"`
		DB          int    `mapstructure:"db"`
		MaxIdle     int    `mapstructure:"max_idle"`
		MaxActive   int    `mapstructure:"max_active"`
		IdleTimeout int    `mapstructure:"idle_timeout"` // 秒
	} `mapstructure:"redis"`
	RabbitMQ struct {
		Enabled     bool   `mapstructure:"enabled"`
		Addr        string `mapstructure:"addr"`
		Username    string `mapstructure:"username"`
		Password    string `mapstructure:"password"`
		VirtualHost string `mapstructure:"virtual_host"`
		Port        int    `mapstructure:"port"`
		Timeout     int    `mapstructure:"timeout"` // 秒
		RetryCount  int    `mapstructure:"retry_count"`
	} `mapstructure:"rabbitmq"`
	WebSocket struct {
		Port            int    `mapstructure:"port"`
		Host            string `mapstructure:"host"`
		ReadBufferSize  int    `mapstructure:"read_buffer_size"`
		WriteBufferSize int    `mapstructure:"write_buffer_size"`
		WriteWait       int    `mapstructure:"write_wait"`       // 秒
		PongWait        int    `mapstructure:"pong_wait"`        // 秒
		PingPeriod      int    `mapstructure:"ping_period"`      // 秒
		MaxMessageSize  int    `mapstructure:"max_message_size"` // KB
	} `mapstructure:"websocket"`
	HTTPClient struct {
		Timeout               int  `mapstructure:"timeout"`
		RetryCount            int  `mapstructure:"retry_count"`
		RetryWaitTime         int  `mapstructure:"retry_wait_time"`
		RetryMaxWaitTime      int  `mapstructure:"retry_max_wait_time"`
		MaxIdleConns          int  `mapstructure:"max_idle_conns"`
		IdleConnTimeout       int  `mapstructure:"idle_conn_timeout"`
		TLSInsecureSkipVerify bool `mapstructure:"tls_insecure_skip_verify"`
	} `mapstructure:"http_client"`
}

var AppConfig *Config

func LoadConfig(configPath string) (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yml")

	if configPath != "" {
		viper.AddConfigPath(configPath)
	}
	viper.AddConfigPath("./config")
	viper.AddConfigPath(".")

	err := viper.ReadInConfig()
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var config Config
	err = viper.Unmarshal(&config)
	if err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	AppConfig = &config
	return &config, nil
}
