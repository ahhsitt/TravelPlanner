package agents

import (
	"context"
	"fmt"
	"strings"

	"github.com/ahhsitt/helloagents-go/pkg/agents"
	"github.com/ahhsitt/helloagents-go/pkg/core/llm"
	"github.com/ahhsitt/travel-planner/internal/models"
)

// PlannerAgent 行程规划Agent
type PlannerAgent struct {
	agent *agents.SimpleAgent
}

// NewPlannerAgent 创建行程规划Agent
func NewPlannerAgent(provider llm.Provider) (*PlannerAgent, error) {
	agent, err := agents.NewSimple(provider,
		agents.WithName("行程规划专家"),
		agents.WithSystemPrompt(PlannerAgentPrompt),
	)
	if err != nil {
		return nil, fmt.Errorf("创建行程规划Agent失败: %w", err)
	}

	return &PlannerAgent{agent: agent}, nil
}

// Plan 执行行程规划
func (p *PlannerAgent) Plan(ctx context.Context, req *models.TripRequest, attractions, weather, hotels string) (string, error) {
	query := p.BuildQuery(req, attractions, weather, hotels)
	input := agents.Input{Query: query}
	output, err := p.agent.Run(ctx, input)
	if err != nil {
		return "", err
	}
	return output.Response, nil
}

// Name 返回Agent名称
func (p *PlannerAgent) Name() string {
	return "行程规划专家"
}

// Run 执行Agent任务
func (p *PlannerAgent) Run(ctx context.Context, query string) (string, error) {
	input := agents.Input{Query: query}
	output, err := p.agent.Run(ctx, input)
	if err != nil {
		return "", err
	}
	return output.Response, nil
}

// BuildQuery 构建行程规划查询，整合所有收集的信息
func (p *PlannerAgent) BuildQuery(req *models.TripRequest, attractions, weather, hotels string) string {
	preferences := "无"
	if len(req.Preferences) > 0 {
		preferences = strings.Join(req.Preferences, ", ")
	}

	query := fmt.Sprintf(`请根据以下信息生成%s的%d天旅行计划:

**基本信息:**
- 城市: %s
- 日期: %s 至 %s
- 天数: %d天
- 交通方式: %s
- 住宿: %s
- 偏好: %s

**景点信息:**
%s

**天气信息:**
%s

**酒店信息:**
%s

**要求:**
1. 每天安排2-3个景点
2. 每天必须包含早中晚三餐
3. 每天推荐一个具体的酒店(从酒店信息中选择)
4. 考虑景点之间的距离和交通方式
5. 返回完整的JSON格式数据
6. 景点的经纬度坐标要真实准确`,
		req.City, req.TravelDays,
		req.City, req.StartDate, req.EndDate, req.TravelDays,
		req.Transportation, req.Accommodation, preferences,
		attractions, weather, hotels)

	if req.FreeTextInput != "" {
		query += fmt.Sprintf("\n\n**额外要求:** %s", req.FreeTextInput)
	}

	return query
}
