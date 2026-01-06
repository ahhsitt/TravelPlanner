package agents

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/ahhsitt/helloagents-go/pkg/protocols/mcp"
	"github.com/ahhsitt/travel-planner/internal/config"
)

var (
	mcpClient     *mcp.Client
	mcpClientOnce sync.Once
	mcpClientErr  error
)

// GetMCPClient 返回单例的MCP客户端实例
func GetMCPClient() (*mcp.Client, error) {
	mcpClientOnce.Do(func() {
		cfg := config.Get()
		mcpClient, mcpClientErr = CreateMCPClient(cfg)
	})
	return mcpClient, mcpClientErr
}

// CreateMCPClient 创建高德地图MCP客户端
func CreateMCPClient(cfg *config.Config) (*mcp.Client, error) {
	if cfg.AmapAPIKey == "" {
		return nil, fmt.Errorf("未配置AMAP_API_KEY")
	}

	transport, err := mcp.NewStdioTransport(mcp.StdioTransportConfig{
		Command: "uvx",
		Args:    []string{"amap-mcp-server"},
		Env: map[string]string{
			"AMAP_MAPS_API_KEY": cfg.AmapAPIKey,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("创建传输层失败: %w", err)
	}

	client := mcp.NewClient(transport)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := client.Initialize(ctx); err != nil {
		return nil, fmt.Errorf("初始化MCP客户端失败: %w", err)
	}

	return client, nil
}

// ResetMCPClient 重置MCP客户端（用于测试）
func ResetMCPClient() {
	mcpClientOnce = sync.Once{}
	mcpClient = nil
	mcpClientErr = nil
}
