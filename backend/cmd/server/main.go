// Package main 提供旅行规划服务器的入口
package main

import (
	"fmt"
	"os"

	"github.com/ahhsitt/travel-planner/internal/api"
	"github.com/ahhsitt/travel-planner/internal/config"
	"github.com/ahhsitt/travel-planner/internal/logger"
)

const banner = `
╔════════════════════════════════════════════════════════════╗
║                                                            ║
║   TravelPlanner - 智能旅行助手                             ║
║                                                            ║
║   基于 HelloAgents Go 框架构建                             ║
║                                                            ║
╚════════════════════════════════════════════════════════════╝
`

func main() {
	fmt.Print(banner)

	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载配置失败: %v\n", err)
		os.Exit(1)
	}

	// 初始化日志
	logger.Init(logger.Config{
		Level:      cfg.LogLevel,
		File:       cfg.LogFile,
		MaxSize:    cfg.LogMaxSize,
		MaxBackups: cfg.LogMaxBackups,
	})

	// 打印配置信息
	cfg.Print()

	// 验证配置
	if err := cfg.Validate(); err != nil {
		logger.Error("配置验证失败", "error", err)
		os.Exit(1)
	}
	logger.Info("配置验证通过")

	// 设置路由
	router := api.SetupRouter(cfg)

	// 打印服务器信息
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	logger.Info("服务器启动", "addr", "http://"+addr, "docs", "http://"+addr+"/docs")

	// 启动服务器
	if err := router.Run(addr); err != nil {
		logger.Error("服务器启动失败", "error", err)
		os.Exit(1)
	}
}
