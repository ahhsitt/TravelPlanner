package agents

import (
	"context"
	"fmt"

	"github.com/ahhsitt/helloagents-go/pkg/agents"
	"github.com/ahhsitt/helloagents-go/pkg/core/llm"
)

// WeatherAgent 天气查询Agent
type WeatherAgent struct {
	agent *agents.SimpleAgent
}

// NewWeatherAgent 创建天气查询Agent
func NewWeatherAgent(provider llm.Provider) (*WeatherAgent, error) {
	agent, err := agents.NewSimple(provider,
		agents.WithName("天气查询专家"),
		agents.WithSystemPrompt(WeatherAgentPrompt),
	)
	if err != nil {
		return nil, fmt.Errorf("创建天气查询Agent失败: %w", err)
	}

	return &WeatherAgent{agent: agent}, nil
}

// Query 执行天气查询
func (w *WeatherAgent) Query(ctx context.Context, city string) (string, error) {
	query := w.BuildQuery(city)
	input := agents.Input{Query: query}
	output, err := w.agent.Run(ctx, input)
	if err != nil {
		return "", err
	}
	return output.Response, nil
}

// Name 返回Agent名称
func (w *WeatherAgent) Name() string {
	return "天气查询专家"
}

// Run 执行Agent任务
func (w *WeatherAgent) Run(ctx context.Context, query string) (string, error) {
	input := agents.Input{Query: query}
	output, err := w.agent.Run(ctx, input)
	if err != nil {
		return "", err
	}
	return output.Response, nil
}

// BuildQuery 构建天气查询请求
func (w *WeatherAgent) BuildQuery(city string) string {
	return fmt.Sprintf("请查询%s的天气信息", city)
}
