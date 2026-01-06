package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ahhsitt/travel-planner/internal/logger"
	"github.com/ahhsitt/travel-planner/internal/models"
	"github.com/ahhsitt/travel-planner/internal/services"
)

// GetWeather 处理 GET /api/map/weather 请求，查询天气信息
func GetWeather(c *gin.Context) {
	city := c.Query("city")
	if city == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success:   false,
			Message:   "city参数是必填项",
			ErrorCode: "INVALID_REQUEST",
		})
		return
	}

	// 获取AMap MCP服务
	amapService, err := services.GetAmapMCPService()
	if err != nil {
		// MCP服务不可用，返回空结果（优雅降级）
		logger.Warn("AMap MCP服务不可用", "error", err)
		c.JSON(http.StatusOK, models.WeatherResponse{
			Success: true,
			Message: "MCP服务不可用，返回空结果",
			Data:    []models.WeatherInfo{},
		})
		return
	}

	// 调用MCP查询天气
	weatherInfos, err := amapService.GetWeather(c.Request.Context(), city)
	if err != nil {
		logger.Warn("天气查询失败", "error", err)
		c.JSON(http.StatusOK, models.WeatherResponse{
			Success: true,
			Message: fmt.Sprintf("天气查询失败: %v", err),
			Data:    []models.WeatherInfo{},
		})
		return
	}

	c.JSON(http.StatusOK, models.WeatherResponse{
		Success: true,
		Message: fmt.Sprintf("天气查询完成，获取%d天预报", len(weatherInfos)),
		Data:    weatherInfos,
	})
}

// PlanRoute 处理 POST /api/map/route 请求，规划路线
func PlanRoute(c *gin.Context) {
	var req models.RouteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success:   false,
			Message:   "请求参数无效: origin_address和destination_address是必填项",
			ErrorCode: "INVALID_REQUEST",
		})
		return
	}

	// 默认路线类型
	if req.RouteType == "" {
		req.RouteType = "walking"
	}

	// 获取AMap MCP服务
	amapService, err := services.GetAmapMCPService()
	if err != nil {
		// MCP服务不可用，返回空结果（优雅降级）
		logger.Warn("AMap MCP服务不可用", "error", err)
		c.JSON(http.StatusOK, models.RouteResponse{
			Success: true,
			Message: "MCP服务不可用，返回空结果",
			Data:    nil,
		})
		return
	}

	// 确定城市参数（公交路线需要）
	city := req.OriginCity
	if city == "" {
		city = req.DestinationCity
	}

	// 调用MCP规划路线
	routeInfo, err := amapService.PlanRoute(c.Request.Context(), req.OriginAddress, req.DestinationAddress, req.RouteType, city)
	if err != nil {
		logger.Warn("路线规划失败", "error", err)
		c.JSON(http.StatusOK, models.RouteResponse{
			Success: true,
			Message: fmt.Sprintf("路线规划失败: %v", err),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, models.RouteResponse{
		Success: true,
		Message: "路线规划完成",
		Data:    routeInfo,
	})
}
