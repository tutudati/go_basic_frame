package main

import (
	"os"
	"tcloud_server/cmd/root"
)

func main() {
	// 直接使用Cobra根命令处理所有命令
	// 所有子命令（包括server和websocket）已在root包中注册
	if err := root.RootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}