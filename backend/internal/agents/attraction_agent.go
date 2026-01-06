package agents

import (
	"context"
	"fmt"
	"strings"

	"github.com/ahhsitt/helloagents-go/pkg/agents"
	"github.com/ahhsitt/helloagents-go/pkg/core/llm"
)

// AttractionAgent 景点搜索Agent
type AttractionAgent struct {
	agent *agents.SimpleAgent
}

// NewAttractionAgent 创建景点搜索Agent
func NewAttractionAgent(provider llm.Provider) (*AttractionAgent, error) {
	agent, err := agents.NewSimple(provider,
		agents.WithName("景点搜索专家"),
		agents.WithSystemPrompt(AttractionAgentPrompt),
	)
	if err != nil {
		return nil, fmt.Errorf("创建景点搜索Agent失败: %w", err)
	}

	return &AttractionAgent{agent: agent}, nil
}

// Search 执行景点搜索
func (a *AttractionAgent) Search(ctx context.Context, city string, preferences []string) (string, error) {
	query := buildAttractionQuery(city, preferences)
	input := agents.Input{Query: query}
	output, err := a.agent.Run(ctx, input)
	if err != nil {
		return "", err
	}
	return output.Response, nil
}

// buildAttractionQuery 构建景点搜索查询
func buildAttractionQuery(city string, preferences []string) string {
	keywords := "景点"
	if len(preferences) > 0 {
		keywords = preferences[0]
	}
	return fmt.Sprintf("请使用amap_maps_text_search工具搜索%s的%s相关景点。\n[TOOL_CALL:amap_maps_text_search:keywords=%s,city=%s]",
		city, keywords, keywords, city)
}

// Name 返回Agent名称
func (a *AttractionAgent) Name() string {
	return "景点搜索专家"
}

// Run 执行Agent任务
func (a *AttractionAgent) Run(ctx context.Context, query string) (string, error) {
	input := agents.Input{Query: query}
	output, err := a.agent.Run(ctx, input)
	if err != nil {
		return "", err
	}
	return output.Response, nil
}

// BuildQuery 根据请求构建景点搜索查询
func (a *AttractionAgent) BuildQuery(city string, preferences []string) string {
	keywords := "景点"
	if len(preferences) > 0 {
		keywords = strings.Join(preferences, " ")
	}
	return fmt.Sprintf("请使用amap_maps_text_search工具搜索%s的%s相关景点。\n[TOOL_CALL:amap_maps_text_search:keywords=%s,city=%s]",
		city, keywords, keywords, city)
}
