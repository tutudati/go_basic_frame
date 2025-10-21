package websocket

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
	"tcloud_server/config"
	"tcloud_server/pkg/logger"
	"tcloud_server/pkg/websocket"
	"go.uber.org/zap"

	"github.com/spf13/cobra"
)

// GetWSCommand 获取websocket子命令
func GetWSCommand() *cobra.Command {
	wsCmd := &cobra.Command{
		Use:   "websocket",
		Short: "WebSocket服务管理",
		Long:  "WebSocket服务管理命令，用于启动和停止WebSocket服务",
	}

	// 添加子命令
	wsCmd.AddCommand(getStartCommand())
	wsCmd.AddCommand(getStopCommand())

	return wsCmd
}

// getStartCommand 获取启动命令
func getStartCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "启动WebSocket服务",
		Long:  "启动独立的WebSocket服务，提供实时通信能力",
		RunE:  startWebSocketServer,
	}
}

// getStopCommand 获取停止命令
func getStopCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "停止WebSocket服务",
		Long:  "停止正在运行的WebSocket服务",
		RunE:  stopWebSocketServer,
	}
}

// StartWebSocketServer 导出的启动WebSocket服务器函数
func StartWebSocketServer(configPath string) error {
	// 创建一个临时的命令对象
	cmd := &cobra.Command{}
	cmd.Flags().String("config", configPath, "配置文件路径")
	return startWebSocketServer(cmd, nil)
}

// startWebSocketServer 启动WebSocket服务器
func startWebSocketServer(cmd *cobra.Command, args []string) error {
	// 获取配置文件路径
	configPath := cmd.Flag("config").Value.String()
	if configPath == "" {
		configPath = "./config"
	}

	// 加载配置
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return fmt.Errorf("加载配置失败: %w", err)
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

	if err := logger.Init(logConfig); err != nil {
		return fmt.Errorf("初始化日志失败: %w", err)
	}
	defer logger.Sync()

	logger.Info("WebSocket服务启动中...")

	// 从全局配置初始化WebSocket管理器
	websocket.InitFromGlobalConfig()

	// 从全局配置读取WebSocket地址
	serverAddr := fmt.Sprintf("%s:%d", cfg.WebSocket.Host, cfg.WebSocket.Port)
	logger.Info("WebSocket服务启动配置",
		zap.String("address", serverAddr),
		zap.Int("read_buffer_size", cfg.WebSocket.ReadBufferSize),
		zap.Int("write_buffer_size", cfg.WebSocket.WriteBufferSize),
	)

	// 创建上下文用于优雅关闭
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 启动服务器
	serverErrCh := make(chan error, 1)
	go func() {
			if err := websocket.Start(ctx, serverAddr, nil); err != nil {
			serverErrCh <- fmt.Errorf("启动WebSocket服务失败: %w", err)
		}
	}()

	// 等待服务启动
	select {
	case err := <-serverErrCh:
		return err
	case <-time.After(1 * time.Second):
		// 假设1秒后服务已启动
		logger.Info("WebSocket服务启动成功", zap.String("address", serverAddr))
	}

	// 设置信号处理
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	logger.Info("WebSocket服务运行中，按 Ctrl+C 停止")

	// 等待中断信号
	<-sigCh

	logger.Info("正在优雅关闭WebSocket服务...")

	// 取消上下文，触发关闭
	cancel()

	// 等待服务完全关闭
	time.Sleep(2 * time.Second)

	logger.Info("WebSocket服务已停止")

	return nil
}

// StopWebSocketServer 导出的停止WebSocket服务器函数
func StopWebSocketServer() error {
	return stopWebSocketServer(&cobra.Command{}, nil)
}

// stopWebSocketServer 停止WebSocket服务器
func stopWebSocketServer(cmd *cobra.Command, args []string) error {
	// 在实际项目中，这里可以实现通过信号、API调用或其他方式停止服务
	// 目前简单实现为提示用户手动停止
	logger.Info("WebSocket服务停止命令被调用")
	logger.Info("注意：当前版本需要手动终止WebSocket服务进程")
	logger.Info("在生产环境中，建议实现通过PID文件或系统服务管理停止服务")

	// 如果有PID文件，可以读取PID并发送信号
	// 这里仅作为示例
	fmt.Println("请手动终止WebSocket服务进程，或使用kill命令")

	return nil
}