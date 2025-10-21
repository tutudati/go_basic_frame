package server

import (
	"context"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"tcloud_server/config"
	"tcloud_server/internal/middleware"
	"tcloud_server/internal/route"
	"tcloud_server/pkg/httpclient"
	"tcloud_server/pkg/logger"
	"tcloud_server/pkg/mongodb"
	"tcloud_server/pkg/rabbitmq"
	"tcloud_server/pkg/redis"
	"tcloud_server/pkg/websocket"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

// StartServer 启动服务器
func StartServer(configPath string) error {
	// 加载配置
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return fmt.Errorf("加载配置失败: %w", err)
	}

	// 如果启用了配置热更新，设置配置文件监控
	if cfg.Server.EnableHotReload {
		setupHotReload()
		logger.Info("配置热更新已启用", zap.Int("interval_seconds", cfg.Server.HotReloadInterval))
	} else {
		logger.Info("配置热更新未启用")
	}

	// 如果启用了代码热更新，设置代码文件监控
	if cfg.Server.EnableCodeHotReload {
		go setupCodeHotReload(cfg)
		logger.Info("代码热更新已启用",
			zap.Strings("directories", cfg.Server.CodeReloadDirs),
			zap.Strings("extensions", cfg.Server.CodeReloadExts),
		)
	} else {
		logger.Info("代码热更新未启用")
	}

	// 初始化日志
	logConfig := &logger.Config{
		Level:      cfg.Logger.Level,
		FilePath:   cfg.Logger.FilePath,
		MaxSize:    cfg.Logger.MaxSize,
		MaxAge:     cfg.Logger.MaxAge,
		MaxBackups: cfg.Logger.MaxBackups,
		Compress:   cfg.Logger.Compress,
	}

	if logErr := logger.Init(logConfig); logErr != nil {
		return fmt.Errorf("初始化日志失败: %w", err)
	}
	defer logger.Sync() // 确保程序退出时同步日志

	// 初始化Redis客户端（如果启用）
	var redisClient *redis.Client
	if cfg.Redis.Enabled {
		redisConfig := redis.Config{
			Addr:        cfg.Redis.Addr,
			Password:    cfg.Redis.Password,
			DB:          cfg.Redis.DB,
			MaxIdle:     cfg.Redis.MaxIdle,
			MaxActive:   cfg.Redis.MaxActive,
			IdleTimeout: time.Duration(cfg.Redis.IdleTimeout) * time.Second,
		}

		redisClient, err = redis.NewClient(redisConfig)
		if err != nil {
			logger.Error("Redis连接失败", zap.Error(err))
			return fmt.Errorf("初始化Redis失败: %w", err)
		}
		defer redisClient.Close()
	} else {
		logger.Info("Redis服务未启用，跳过初始化")
	}

	// 初始化MongoDB（如果启用）
	if cfg.MongoDB.Enabled {
		mongoConfig := mongodb.Config{
			URI:      cfg.MongoDB.URI,
			Host:     cfg.MongoDB.Host,
			Port:     cfg.MongoDB.Port,
			Username: cfg.MongoDB.Username,
			Password: cfg.MongoDB.Password,
			Database: cfg.MongoDB.Database,
			Timeout:  cfg.MongoDB.Timeout,
			PoolSize: cfg.MongoDB.PoolSize,
		}
		if err := mongodb.Init(mongoConfig); err != nil {
			logger.Error("MongoDB连接失败")
			return fmt.Errorf("初始化MongoDB失败: %w", err)
		}
		defer mongodb.CloseInstance()
	} else {
		logger.Info("MongoDB服务未启用，跳过初始化")
	}

	// 初始化HTTP客户端
	httpConfig := httpclient.Config{
		Timeout:               time.Duration(cfg.HTTPClient.Timeout) * time.Second,
		RetryCount:            cfg.HTTPClient.RetryCount,
		RetryWaitTime:         time.Duration(cfg.HTTPClient.RetryWaitTime) * time.Second,
		RetryMaxWaitTime:      time.Duration(cfg.HTTPClient.RetryMaxWaitTime) * time.Second,
		MaxIdleConns:          cfg.HTTPClient.MaxIdleConns,
		IdleConnTimeout:       time.Duration(cfg.HTTPClient.IdleConnTimeout) * time.Second,
		TLSInsecureSkipVerify: cfg.HTTPClient.TLSInsecureSkipVerify,
	}
	if err := httpclient.Init(httpConfig); err != nil {
		logger.Error("HTTP客户端初始化失败")
		return fmt.Errorf("初始化HTTP客户端失败: %w", err)
	}
	defer httpclient.CloseInstance()

	// 从全局配置初始化WebSocket管理器
	websocket.InitFromGlobalConfig()

	// 初始化RabbitMQ服务（如果启用）
	if cfg.RabbitMQ.Enabled {
		if err := rabbitmq.InitFromGlobalConfig(); err != nil {
			logger.Error("初始化RabbitMQ失败，将继续启动其他服务", zap.Error(err))
			// 不返回错误，允许服务器继续启动其他组件
		} else {
			defer rabbitmq.CloseInstance()
		}
	} else {
		logger.Info("RabbitMQ服务未启用，跳过初始化")
	}

	// 设置WebSocket消息处理器
	websocket.SetMessageHandler(func(client *websocket.Client, message []byte) {
		logger.Info("收到WebSocket消息",
			zap.String("client_id", client.ID),
			zap.String("message", string(message)),
		)
		// 回显消息给客户端
		_ = client.SendJSON(map[string]interface{}{
			"type":    "echo",
			"message": string(message),
			"time":    time.Now().Format(time.RFC3339),
		})
	})

	websocket.SetConnectHandler(func(client *websocket.Client) {
		logger.Info("WebSocket客户端连接",
			zap.String("client_id", client.ID),
			zap.Int("total_clients", websocket.GetClientCount()),
		)
	})

	websocket.SetDisconnectHandler(func(client *websocket.Client) {
		logger.Info("WebSocket客户端断开连接",
			zap.String("client_id", client.ID),
			zap.Int("total_clients", websocket.GetClientCount()),
		)
	})

	// 记录Redis连接成功日志（如果启用）
	if cfg.Redis.Enabled {
		logger.Info("Redis连接成功",
			zap.String("addr", cfg.Redis.Addr),
			zap.Int("db", cfg.Redis.DB),
		)
	}

	// 记录启动日志
	logger.Info("服务器启动",
		zap.String("host", cfg.Server.Host),
		zap.Int("port", cfg.Server.Port),
		zap.String("log_level", cfg.Logger.Level),
		zap.String("log_file", cfg.Logger.FilePath),
	)

	// 根据配置设置Gin模式
	gin.SetMode(cfg.Server.GinMode)
	logger.Info("Gin模式已设置", zap.String("mode", cfg.Server.GinMode))

	// 创建Gin引擎（不使用默认中间件，我们自己添加）
	router := gin.New()

	// 使用中间件
	router.Use(logger.GinLoggerMiddleware())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.RecoveryMiddleware())

	// 注册路由
	route.RegisterRoutes(router)

	// 启动服务器
	serverAddr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	logger.Info("服务器启动成功",
		zap.String("address", serverAddr),
		zap.Bool("hot_reload", cfg.Server.EnableHotReload),
	)

	// 设置优雅关闭的上下文
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 启动HTTP服务器
	go func() {
		if err := router.Run(serverAddr); err != nil {
			logger.Error("服务器启动失败", zap.Error(err))
			cancel()
		}
	}()

	// 等待终止信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-ctx.Done():
		logger.Info("服务器上下文已取消")
	case sig := <-sigCh:
		logger.Info("收到终止信号", zap.String("signal", sig.String()))
		// 优雅关闭服务器，给现有连接一些时间完成
		logger.Info("正在优雅关闭服务器...")
	}

	return nil
}

// setupHotReload 设置配置文件热更新
func setupHotReload() {
	// 设置viper监控配置文件变化
	viper.WatchConfig()

	// 监听配置文件变化事件
	viper.OnConfigChange(func(e fsnotify.Event) {
		logger.Info("配置文件已变更，正在重新加载", zap.String("file", e.Name))

		// 重新加载配置
		var newConfig config.Config
		if err := viper.Unmarshal(&newConfig); err != nil {
			logger.Error("重新加载配置失败", zap.Error(err))
			return
		}

		// 更新全局配置
		config.AppConfig = &newConfig
		logger.Info("配置文件重新加载成功")
	})
}

// setupCodeHotReload 设置代码文件热更新
func setupCodeHotReload(cfg *config.Config) {
	// 创建文件监控器
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		logger.Error("创建文件监控器失败", zap.Error(err))
		return
	}
	defer watcher.Close()

	// 添加需要监控的目录
	for _, dir := range cfg.Server.CodeReloadDirs {
		absDir, err := filepath.Abs(dir)
		if err != nil {
			logger.Error("获取目录绝对路径失败", zap.String("dir", dir), zap.Error(err))
			continue
		}

		// 递归监控目录
		if err := filepath.Walk(absDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				if err := watcher.Add(path); err != nil {
					logger.Error("添加监控目录失败", zap.String("path", path), zap.Error(err))
				}
			}
			return nil
		}); err != nil {
			logger.Error("遍历目录失败", zap.String("dir", dir), zap.Error(err))
		}
	}

	// 缓存最后一次重新加载的时间，避免频繁触发
	lastReloadTime := time.Now()

	// 监控文件变更
	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}

			// 检查文件扩展名
			matchedExt := false
			for _, ext := range cfg.Server.CodeReloadExts {
				if filepath.Ext(event.Name) == ext {
					matchedExt = true
					break
				}
			}
			if !matchedExt {
				continue
			}

			// 检查事件类型
			if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove) == 0 {
				continue
			}

			// 避免频繁触发
			if time.Since(lastReloadTime) < time.Duration(cfg.Server.HotReloadInterval)*time.Second {
				continue
			}

			logger.Info("检测到代码变更", zap.String("file", event.Name), zap.String("op", event.Op.String()))
			lastReloadTime = time.Now()

			// 重新编译程序
			go rebuildAndRestart()

		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			logger.Error("文件监控错误", zap.Error(err))
		}
	}
}

// rebuildAndRestart 重新编译并重启服务
func rebuildAndRestart() {
	logger.Info("开始重新编译程序...")

	// 编译命令
	cmd := exec.Command("go", "build", "-o", "tcloud_server", "main.go")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		logger.Error("编译失败", zap.Error(err))
		return
	}

	logger.Info("编译成功，准备重启服务...")

	// 创建一个临时的启动脚本
	startupScript := `#!/bin/bash
# 等待一段时间确保旧进程完全关闭
sleep 3
# 启动新的服务进程
./tcloud_server server
`

	// 写入临时脚本
	err := ioutil.WriteFile("/tmp/restart_server.sh", []byte(startupScript), 0755)
	if err != nil {
		logger.Error("创建重启脚本失败", zap.Error(err))
		return
	}

	// 在后台运行重启脚本
	restartCmd := exec.Command("bash", "/tmp/restart_server.sh")
	restartCmd.Stdout = os.Stdout
	restartCmd.Stderr = os.Stderr
	restartCmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true, // 创建新的进程组，避免被当前进程终止信号影响
	}

	// 非阻塞方式启动重启脚本
	if err := restartCmd.Start(); err != nil {
		logger.Error("启动重启脚本失败", zap.Error(err))
		return
	}

	logger.Info("重启脚本已启动，将在旧进程关闭后启动新服务")

	// 发送SIGTERM信号给当前进程，触发优雅关闭
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		logger.Error("发送关闭信号失败", zap.Error(err))
		return
	}
}

// 现在通过root包直接调用StartServer函数，无需反射注入
