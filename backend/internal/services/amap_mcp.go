// Package services 提供外部服务集成功能
package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/ahhsitt/helloagents-go/pkg/tools/builtin"
	"github.com/ahhsitt/travel-planner/internal/config"
	"github.com/ahhsitt/travel-planner/internal/logger"
	"github.com/ahhsitt/travel-planner/internal/models"
)

// AmapMCPService 高德地图MCP服务，使用MCPTool封装
type AmapMCPService struct {
	mcpTool *builtin.MCPTool
	mu      sync.RWMutex
}

var (
	amapService     *AmapMCPService
	amapServiceOnce sync.Once
	amapServiceErr  error
)

// GetAmapMCPService 返回单例的高德地图MCP服务实例
func GetAmapMCPService() (*AmapMCPService, error) {
	amapServiceOnce.Do(func() {
		cfg := config.Get()

		if cfg.AmapAPIKey == "" {
			amapServiceErr = fmt.Errorf("未配置AMAP_API_KEY")
			return
		}

		logger.Info("初始化高德地图MCP服务")

		// 使用 builtin.MCPTool 创建MCP工具
		mcpTool := builtin.NewMCPTool(
			builtin.WithMCPName("amap"),
			builtin.WithMCPDescription("高德地图服务,支持POI搜索、路线规划、天气查询等功能"),
			builtin.WithMCPCommand("uvx", "amap-mcp-server"),
			builtin.WithMCPEnv(map[string]string{
				"AMAP_MAPS_API_KEY": cfg.AmapAPIKey,
			}),
			builtin.WithMCPAutoExpand(true), // 自动展开为独立工具
		)

		// 初始化并获取展开的工具
		expandedTools := mcpTool.GetExpandedTools()
		if len(expandedTools) > 0 {
			toolNames := make([]string, 0, 5)
			for i, tool := range expandedTools {
				if i < 5 {
					toolNames = append(toolNames, tool.Name())
				}
			}
			logger.Info("MCP工具初始化成功", "tools_count", len(expandedTools), "sample_tools", toolNames)
		} else {
			logger.Warn("MCP工具初始化完成，但未发现可用工具")
		}

		amapService = &AmapMCPService{
			mcpTool: mcpTool,
		}
	})

	return amapService, amapServiceErr
}

// ResetAmapMCPService 重置服务（用于测试）
func ResetAmapMCPService() {
	amapServiceOnce = sync.Once{}
	if amapService != nil && amapService.mcpTool != nil {
		amapService.mcpTool.Close()
	}
	amapService = nil
	amapServiceErr = nil
}

// GetMCPTool 返回底层的MCPTool实例（供Agent使用）
func (s *AmapMCPService) GetMCPTool() *builtin.MCPTool {
	return s.mcpTool
}

// GetExpandedTools 获取展开的工具列表（供Agent添加工具使用）
func (s *AmapMCPService) GetExpandedTools() []interface{} {
	tools := s.mcpTool.GetExpandedTools()
	result := make([]interface{}, len(tools))
	for i, t := range tools {
		result[i] = t
	}
	return result
}

// SearchPOI 搜索兴趣点
// MCP工具: maps_text_search
func (s *AmapMCPService) SearchPOI(ctx context.Context, keywords, city string, cityLimit bool) ([]models.POIInfo, error) {
	if s.mcpTool == nil {
		return nil, fmt.Errorf("MCP工具未初始化")
	}

	// 使用MCPTool的Execute方法调用工具
	result, err := s.mcpTool.Execute(ctx, map[string]interface{}{
		"action":    "call_tool",
		"tool_name": "maps_text_search",
		"arguments": map[string]interface{}{
			"keywords":  keywords,
			"city":      city,
			"citylimit": strconv.FormatBool(cityLimit),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("调用maps_text_search失败: %w", err)
	}

	// 解析结果
	return parsePOIResult(result)
}

// GetWeather 获取天气信息
// MCP工具: maps_weather
func (s *AmapMCPService) GetWeather(ctx context.Context, city string) ([]models.WeatherInfo, error) {
	if s.mcpTool == nil {
		return nil, fmt.Errorf("MCP工具未初始化")
	}

	result, err := s.mcpTool.Execute(ctx, map[string]interface{}{
		"action":    "call_tool",
		"tool_name": "maps_weather",
		"arguments": map[string]interface{}{
			"city": city,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("调用maps_weather失败: %w", err)
	}

	return parseWeatherResult(result)
}

// PlanRoute 规划路线
// MCP工具: maps_direction_walking_by_address / maps_direction_driving_by_address / maps_direction_transit_integrated_by_address
func (s *AmapMCPService) PlanRoute(ctx context.Context, origin, dest, routeType, city string) (*models.RouteInfo, error) {
	if s.mcpTool == nil {
		return nil, fmt.Errorf("MCP工具未初始化")
	}

	// 根据路线类型选择工具
	toolMap := map[string]string{
		"walking": "maps_direction_walking_by_address",
		"driving": "maps_direction_driving_by_address",
		"transit": "maps_direction_transit_integrated_by_address",
	}

	toolName, ok := toolMap[routeType]
	if !ok {
		toolName = "maps_direction_walking_by_address"
	}

	// 构建参数
	arguments := map[string]interface{}{
		"origin_address":      origin,
		"destination_address": dest,
	}

	// 公交路线需要城市参数
	if routeType == "transit" && city != "" {
		arguments["city"] = city
	}

	result, err := s.mcpTool.Execute(ctx, map[string]interface{}{
		"action":    "call_tool",
		"tool_name": toolName,
		"arguments": arguments,
	})
	if err != nil {
		return nil, fmt.Errorf("调用%s失败: %w", toolName, err)
	}

	return parseRouteResult(result, routeType)
}

// GetPOIDetail 获取POI详情
// MCP工具: maps_search_detail
func (s *AmapMCPService) GetPOIDetail(ctx context.Context, poiID string) (*models.POIInfo, error) {
	if s.mcpTool == nil {
		return nil, fmt.Errorf("MCP工具未初始化")
	}

	result, err := s.mcpTool.Execute(ctx, map[string]interface{}{
		"action":    "call_tool",
		"tool_name": "maps_search_detail",
		"arguments": map[string]interface{}{
			"id": poiID,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("调用maps_search_detail失败: %w", err)
	}

	return parsePOIDetailResult(result)
}

// Geocode 地理编码（地址转坐标）
// MCP工具: maps_geo
func (s *AmapMCPService) Geocode(ctx context.Context, address string, city string) (*models.Location, error) {
	if s.mcpTool == nil {
		return nil, fmt.Errorf("MCP工具未初始化")
	}

	arguments := map[string]interface{}{
		"address": address,
	}
	if city != "" {
		arguments["city"] = city
	}

	result, err := s.mcpTool.Execute(ctx, map[string]interface{}{
		"action":    "call_tool",
		"tool_name": "maps_geo",
		"arguments": arguments,
	})
	if err != nil {
		return nil, fmt.Errorf("调用maps_geo失败: %w", err)
	}

	return parseGeoResult(result)
}

// Close 关闭MCP服务
func (s *AmapMCPService) Close() error {
	if s.mcpTool != nil {
		return s.mcpTool.Close()
	}
	return nil
}

// ============ 解析辅助函数 ============

// parsePOIResult 解析POI搜索结果
func parsePOIResult(content string) ([]models.POIInfo, error) {
	if content == "" {
		return []models.POIInfo{}, nil
	}

	// 从MCP返回的结果中提取实际内容
	content = extractResultContent(content)

	// 尝试解析JSON数组
	var pois []models.POIInfo

	// 高德API返回的POI格式
	type amapPOI struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Type     string `json:"type"`
		Address  string `json:"address"`
		Location string `json:"location"` // "经度,纬度" 格式
		Tel      string `json:"tel"`
	}

	var amapPOIs []amapPOI
	if err := json.Unmarshal([]byte(content), &amapPOIs); err != nil {
		// 尝试解析包装对象
		var wrapper struct {
			POIs []amapPOI `json:"pois"`
		}
		if err := json.Unmarshal([]byte(content), &wrapper); err != nil {
			logger.Debug("解析POI结果失败", "error", err)
			return []models.POIInfo{}, nil
		}
		amapPOIs = wrapper.POIs
	}

	// 转换为内部模型
	for _, p := range amapPOIs {
		poi := models.POIInfo{
			ID:      p.ID,
			Name:    p.Name,
			Type:    p.Type,
			Address: p.Address,
			Tel:     p.Tel,
		}

		// 解析坐标
		if p.Location != "" {
			parts := strings.Split(p.Location, ",")
			if len(parts) == 2 {
				poi.Location.Longitude, _ = strconv.ParseFloat(parts[0], 64)
				poi.Location.Latitude, _ = strconv.ParseFloat(parts[1], 64)
			}
		}

		pois = append(pois, poi)
	}

	return pois, nil
}

// parseWeatherResult 解析天气结果
func parseWeatherResult(content string) ([]models.WeatherInfo, error) {
	if content == "" {
		return []models.WeatherInfo{}, nil
	}

	content = extractResultContent(content)

	// 高德天气API返回格式
	type amapForecast struct {
		Date         string `json:"date"`
		DayWeather   string `json:"dayweather"`
		NightWeather string `json:"nightweather"`
		DayTemp      string `json:"daytemp"`
		NightTemp    string `json:"nighttemp"`
		DayWind      string `json:"daywind"`
		DayPower     string `json:"daypower"`
	}

	var forecasts []amapForecast
	if err := json.Unmarshal([]byte(content), &forecasts); err != nil {
		// 尝试解析包装对象
		var wrapper struct {
			Forecasts []amapForecast `json:"forecasts"`
			Casts     []amapForecast `json:"casts"`
		}
		if err := json.Unmarshal([]byte(content), &wrapper); err != nil {
			logger.Debug("解析天气结果失败", "error", err)
			return []models.WeatherInfo{}, nil
		}
		if len(wrapper.Forecasts) > 0 {
			forecasts = wrapper.Forecasts
		} else {
			forecasts = wrapper.Casts
		}
	}

	var weatherInfos []models.WeatherInfo
	for _, f := range forecasts {
		info := models.WeatherInfo{
			Date:          f.Date,
			DayWeather:    f.DayWeather,
			NightWeather:  f.NightWeather,
			WindDirection: f.DayWind,
			WindPower:     f.DayPower,
		}

		// 解析温度
		info.DayTemp, _ = strconv.Atoi(f.DayTemp)
		info.NightTemp, _ = strconv.Atoi(f.NightTemp)

		weatherInfos = append(weatherInfos, info)
	}

	return weatherInfos, nil
}

// parseRouteResult 解析路线规划结果
func parseRouteResult(content string, routeType string) (*models.RouteInfo, error) {
	if content == "" {
		return nil, nil
	}

	content = extractResultContent(content)

	// 简化解析，提取关键信息
	type routeData struct {
		Distance string `json:"distance"`
		Duration string `json:"duration"`
	}

	var data routeData
	if err := json.Unmarshal([]byte(content), &data); err != nil {
		// 尝试解析嵌套结构
		var wrapper struct {
			Route struct {
				Paths []routeData `json:"paths"`
			} `json:"route"`
		}
		if err := json.Unmarshal([]byte(content), &wrapper); err != nil {
			logger.Debug("解析路线结果失败", "error", err)
			return nil, nil
		}
		if len(wrapper.Route.Paths) > 0 {
			data = wrapper.Route.Paths[0]
		}
	}

	route := &models.RouteInfo{
		RouteType: routeType,
	}

	// 解析距离和时长
	route.Distance, _ = strconv.ParseFloat(data.Distance, 64)
	duration, _ := strconv.Atoi(data.Duration)
	route.Duration = duration

	// 生成描述
	distKm := route.Distance / 1000
	durationMin := route.Duration / 60
	route.Description = fmt.Sprintf("距离%.1f公里，预计%d分钟", distKm, durationMin)

	return route, nil
}

// parsePOIDetailResult 解析POI详情结果
func parsePOIDetailResult(content string) (*models.POIInfo, error) {
	if content == "" {
		return nil, nil
	}

	content = extractResultContent(content)

	type amapPOI struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Type     string `json:"type"`
		Address  string `json:"address"`
		Location string `json:"location"`
		Tel      string `json:"tel"`
	}

	var p amapPOI
	if err := json.Unmarshal([]byte(content), &p); err != nil {
		return nil, fmt.Errorf("解析POI详情失败: %w", err)
	}

	poi := &models.POIInfo{
		ID:      p.ID,
		Name:    p.Name,
		Type:    p.Type,
		Address: p.Address,
		Tel:     p.Tel,
	}

	if p.Location != "" {
		parts := strings.Split(p.Location, ",")
		if len(parts) == 2 {
			poi.Location.Longitude, _ = strconv.ParseFloat(parts[0], 64)
			poi.Location.Latitude, _ = strconv.ParseFloat(parts[1], 64)
		}
	}

	return poi, nil
}

// parseGeoResult 解析地理编码结果
func parseGeoResult(content string) (*models.Location, error) {
	if content == "" {
		return nil, nil
	}

	content = extractResultContent(content)

	type geoData struct {
		Location string `json:"location"`
	}

	var data geoData
	if err := json.Unmarshal([]byte(content), &data); err != nil {
		return nil, fmt.Errorf("解析地理编码结果失败: %w", err)
	}

	if data.Location == "" {
		return nil, nil
	}

	parts := strings.Split(data.Location, ",")
	if len(parts) != 2 {
		return nil, nil
	}

	lng, _ := strconv.ParseFloat(parts[0], 64)
	lat, _ := strconv.ParseFloat(parts[1], 64)

	return &models.Location{
		Longitude: lng,
		Latitude:  lat,
	}, nil
}

// extractResultContent 从MCP工具返回结果中提取实际内容
// MCPTool.Execute返回的格式可能是 "工具 'xxx' 执行结果:\n{...}" 或 "工具 'xxx' 执行结果:\n[...]"
func extractResultContent(result string) string {
	// 查找JSON对象和数组的起始位置
	objIdx := strings.Index(result, "{")
	arrIdx := strings.Index(result, "[")

	// 选择较早出现的那个（-1表示未找到）
	if objIdx >= 0 && (arrIdx < 0 || objIdx < arrIdx) {
		// 对象先出现，提取对象
		if endIdx := strings.LastIndex(result, "}"); endIdx >= objIdx {
			return result[objIdx : endIdx+1]
		}
	} else if arrIdx >= 0 {
		// 数组先出现，提取数组
		if endIdx := strings.LastIndex(result, "]"); endIdx >= arrIdx {
			return result[arrIdx : endIdx+1]
		}
	}

	return result
}
