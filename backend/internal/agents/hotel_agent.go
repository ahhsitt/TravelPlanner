package agents

import (
	"context"
	"fmt"

	"github.com/ahhsitt/helloagents-go/pkg/agents"
	"github.com/ahhsitt/helloagents-go/pkg/core/llm"
)

// HotelAgent 酒店推荐Agent
type HotelAgent struct {
	agent *agents.SimpleAgent
}

// NewHotelAgent 创建酒店推荐Agent
func NewHotelAgent(provider llm.Provider) (*HotelAgent, error) {
	agent, err := agents.NewSimple(provider,
		agents.WithName("酒店推荐专家"),
		agents.WithSystemPrompt(HotelAgentPrompt),
	)
	if err != nil {
		return nil, fmt.Errorf("创建酒店推荐Agent失败: %w", err)
	}

	return &HotelAgent{agent: agent}, nil
}

// Search 执行酒店搜索
func (h *HotelAgent) Search(ctx context.Context, city, accommodation string) (string, error) {
	query := h.BuildQuery(city, accommodation)
	input := agents.Input{Query: query}
	output, err := h.agent.Run(ctx, input)
	if err != nil {
		return "", err
	}
	return output.Response, nil
}

// Name 返回Agent名称
func (h *HotelAgent) Name() string {
	return "酒店推荐专家"
}

// Run 执行Agent任务
func (h *HotelAgent) Run(ctx context.Context, query string) (string, error) {
	input := agents.Input{Query: query}
	output, err := h.agent.Run(ctx, input)
	if err != nil {
		return "", err
	}
	return output.Response, nil
}

// BuildQuery 构建酒店搜索查询
func (h *HotelAgent) BuildQuery(city, accommodation string) string {
	return fmt.Sprintf("请搜索%s的%s酒店", city, accommodation)
}
