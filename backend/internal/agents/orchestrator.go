package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/ahhsitt/helloagents-go/pkg/protocols/mcp"
	"github.com/ahhsitt/travel-planner/internal/config"
	"github.com/ahhsitt/travel-planner/internal/logger"
	"github.com/ahhsitt/travel-planner/internal/models"
	"github.com/ahhsitt/travel-planner/internal/services"
)

// MultiAgentTripPlanner 多智能体旅行规划器，协调多个Agent完成旅行规划
type MultiAgentTripPlanner struct {
	provider        interface{}
	mcpClient       *mcp.Client
	attractionAgent *AttractionAgent
	weatherAgent    *WeatherAgent
	hotelAgent      *HotelAgent
	plannerAgent    *PlannerAgent
	initialized     bool
}

var (
	plannerInstance *MultiAgentTripPlanner
	plannerOnce     sync.Once
	plannerErr      error
)

// GetTripPlanner 返回单例的旅行规划器实例
func GetTripPlanner() (*MultiAgentTripPlanner, error) {
	plannerOnce.Do(func() {
		logger.Info("开始初始化多智能体旅行规划系统")

		cfg := config.Get()

		// 获取LLM提供者
		provider, err := services.GetLLM()
		if err != nil {
			plannerErr = fmt.Errorf("获取LLM提供者失败: %w", err)
			return
		}

		planner := &MultiAgentTripPlanner{
			provider: provider,
		}

		// 尝试初始化MCP客户端
		logger.Debug("尝试创建MCP客户端")
		mcpClient, err := CreateMCPClient(cfg)
		if err != nil {
			logger.Warn("MCP客户端创建失败，将使用模拟模式", "error", err)
		} else {
			planner.mcpClient = mcpClient
		}

		// 创建各个Agent
		logger.Debug("创建景点搜索Agent")
		planner.attractionAgent, err = NewAttractionAgent(provider)
		if err != nil {
			plannerErr = err
			return
		}

		logger.Debug("创建天气查询Agent")
		planner.weatherAgent, err = NewWeatherAgent(provider)
		if err != nil {
			plannerErr = err
			return
		}

		logger.Debug("创建酒店推荐Agent")
		planner.hotelAgent, err = NewHotelAgent(provider)
		if err != nil {
			plannerErr = err
			return
		}

		logger.Debug("创建行程规划Agent")
		planner.plannerAgent, err = NewPlannerAgent(provider)
		if err != nil {
			plannerErr = err
			return
		}

		planner.initialized = true
		plannerInstance = planner

		logger.Info("多智能体系统初始化成功")
	})

	return plannerInstance, plannerErr
}

// ResetTripPlanner 重置规划器（用于测试）
func ResetTripPlanner() {
	plannerOnce = sync.Once{}
	plannerInstance = nil
	plannerErr = nil
}

// Name 返回规划器名称
func (p *MultiAgentTripPlanner) Name() string {
	return "多智能体旅行规划系统"
}

// ToolsCount 返回可用工具数量
func (p *MultiAgentTripPlanner) ToolsCount() int {
	if p.mcpClient != nil {
		tools, _ := p.mcpClient.ListTools(context.Background())
		return len(tools)
	}
	return 0
}

// PlanTrip 使用多智能体协作生成旅行计划
func (p *MultiAgentTripPlanner) PlanTrip(req *models.TripRequest) (*models.TripPlan, error) {
	ctx := context.Background()

	logger.Info("开始多智能体协作规划旅行",
		"city", req.City,
		"start_date", req.StartDate,
		"end_date", req.EndDate,
		"travel_days", req.TravelDays,
		"preferences", strings.Join(req.Preferences, ", "),
	)

	// 步骤1: 搜索景点
	logger.Info("步骤1: 搜索景点")
	attractionQuery := p.attractionAgent.BuildQuery(req.City, req.Preferences)
	attractionResponse, err := p.attractionAgent.Run(ctx, attractionQuery)
	if err != nil {
		logger.Warn("景点搜索失败", "error", err)
		attractionResponse = "景点搜索失败,使用默认景点"
	}
	logger.Debug("景点搜索结果", "response", truncateString(attractionResponse, 100))

	// 步骤2: 查询天气
	logger.Info("步骤2: 查询天气")
	weatherQuery := p.weatherAgent.BuildQuery(req.City)
	weatherResponse, err := p.weatherAgent.Run(ctx, weatherQuery)
	if err != nil {
		logger.Warn("天气查询失败", "error", err)
		weatherResponse = "天气查询失败,使用默认天气"
	}
	logger.Debug("天气查询结果", "response", truncateString(weatherResponse, 100))

	// 步骤3: 搜索酒店
	logger.Info("步骤3: 搜索酒店")
	hotelQuery := p.hotelAgent.BuildQuery(req.City, req.Accommodation)
	hotelResponse, err := p.hotelAgent.Run(ctx, hotelQuery)
	if err != nil {
		logger.Warn("酒店搜索失败", "error", err)
		hotelResponse = "酒店搜索失败,使用默认酒店"
	}
	logger.Debug("酒店搜索结果", "response", truncateString(hotelResponse, 100))

	// 步骤4: 生成行程计划
	logger.Info("步骤4: 生成行程计划")
	plannerQuery := p.plannerAgent.BuildQuery(req, attractionResponse, weatherResponse, hotelResponse)
	planResponse, err := p.plannerAgent.Run(ctx, plannerQuery)
	if err != nil {
		logger.Warn("行程规划失败", "error", err)
		return CreateFallbackPlan(req), nil
	}
	logger.Debug("行程规划结果", "response", truncateString(planResponse, 200))

	// 解析响应
	tripPlan, err := p.parseResponse(planResponse, req)
	if err != nil {
		logger.Warn("解析响应失败，使用备用方案", "error", err)
		return CreateFallbackPlan(req), nil
	}

	logger.Info("旅行计划生成完成")

	return tripPlan, nil
}

// parseResponse 解析Agent响应为TripPlan结构
func (p *MultiAgentTripPlanner) parseResponse(response string, req *models.TripRequest) (*models.TripPlan, error) {
	// 尝试从响应中提取JSON
	jsonStr := ExtractJSON(response)
	if jsonStr == "" {
		return nil, fmt.Errorf("响应中未找到JSON")
	}

	var tripPlan models.TripPlan
	if err := json.Unmarshal([]byte(jsonStr), &tripPlan); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %w", err)
	}

	// 为景点添加图片
	p.enrichAttractionImages(&tripPlan)

	return &tripPlan, nil
}

// enrichAttractionImages 为景点添加Unsplash图片
func (p *MultiAgentTripPlanner) enrichAttractionImages(tripPlan *models.TripPlan) {
	unsplashSvc := services.GetUnsplashService()
	logger.Debug("Unsplash配置状态", "configured", unsplashSvc.IsConfigured(), "key_length", len(unsplashSvc.GetAccessKey()))

	if !unsplashSvc.IsConfigured() {
		logger.Debug("Unsplash未配置，跳过图片获取")
		return
	}

	logger.Info("步骤5: 获取景点图片", "city", tripPlan.City, "days", len(tripPlan.Days))

	for dayIdx := range tripPlan.Days {
		logger.Debug("处理景点图片", "day", dayIdx+1, "attractions", len(tripPlan.Days[dayIdx].Attractions))
		for attrIdx := range tripPlan.Days[dayIdx].Attractions {
			attraction := &tripPlan.Days[dayIdx].Attractions[attrIdx]
			if attraction.ImageURL == "" {
				// 使用景点名称搜索图片
				searchQuery := attraction.Name + " " + tripPlan.City
				logger.Debug("搜索图片", "query", searchQuery)
				imageURL := unsplashSvc.GetPhotoURL(searchQuery)
				if imageURL != "" {
					attraction.ImageURL = imageURL
					logger.Debug("获取图片成功", "attraction", attraction.Name)
				} else {
					logger.Debug("未找到图片", "attraction", attraction.Name)
				}
			}
		}
	}
}

// truncateString 截断字符串
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
