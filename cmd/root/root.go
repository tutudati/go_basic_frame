package root

import (
	"github.com/spf13/cobra"
	"tcloud_server/cmd/server"
)

var (
	configPath string
)

// RootCmd 根命令
var RootCmd = &cobra.Command{
	Use:   "ai_service",
	Short: "AI Service API Server",
	Long:  `AI Service API Server - 一个高性能的AI服务后端`,
}

func init() {
	// 添加全局配置文件路径参数
	RootCmd.PersistentFlags().StringVarP(
		&configPath, 
		"config", 
		"c", 
		"./config", 
		"配置文件路径",
	)

	// 注册子命令
	registerCommands()
}

// registerCommands 注册子命令
func registerCommands() {
	// 动态注册server命令，避免导入循环
	RootCmd.AddCommand(getServerCommand())
	// 动态注册websocket命令
	RootCmd.AddCommand(getWebSocketCommand())
}

// getServerCommand 获取server子命令
func getServerCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "server",
		Short: "启动API服务器",
		Long:  "启动AI Service API服务器，提供RESTful API服务",
		RunE:  startServer,
	}
}

// getWebSocketCommand 获取websocket子命令
func getWebSocketCommand() *cobra.Command {
	// 导入websocket包来获取命令
	wsCmd := &cobra.Command{
		Use:   "websocket",
		Short: "WebSocket服务管理",
		Long:  "WebSocket服务管理命令，用于启动和停止WebSocket服务",
	}
	
	// 动态添加子命令，避免导入循环
	wsCmd.AddCommand(
		&cobra.Command{
			Use:   "start",
			Short: "启动WebSocket服务",
			RunE: func(cmd *cobra.Command, args []string) error {
				// 实际执行将在main.go中处理
				return nil
			},
		},
		&cobra.Command{
			Use:   "stop",
			Short: "停止WebSocket服务",
			RunE: func(cmd *cobra.Command, args []string) error {
				// 实际执行将在main.go中处理
				return nil
			},
		},
	)
	
	return wsCmd
}

// startServer 启动服务器
func startServer(cmd *cobra.Command, args []string) error {
	// 获取配置文件路径并调用server包中的StartServer函数启动服务器
	configPath := GetConfigPath()
	return server.StartServer(configPath)
}

// GetConfigPath 获取配置文件路径
func GetConfigPath() string {
	return configPath
}