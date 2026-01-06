package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ahhsitt/travel-planner/internal/logger"
	"github.com/ahhsitt/travel-planner/internal/models"
	"github.com/ahhsitt/travel-planner/internal/services"
)

// SearchPOI 处理 GET /api/poi/search 请求，搜索兴趣点
func SearchPOI(c *gin.Context) {
	var req models.POISearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success:   false,
			Message:   "请求参数无效: keywords和city是必填项",
			ErrorCode: "INVALID_REQUEST",
		})
		return
	}

	// 获取AMap MCP服务
	amapService, err := services.GetAmapMCPService()
	if err != nil {
		// MCP服务不可用，返回空结果（优雅降级）
		logger.Warn("AMap MCP服务不可用", "error", err)
		c.JSON(http.StatusOK, models.POISearchResponse{
			Success: true,
			Message: "MCP服务不可用，返回空结果",
			Data:    []models.POIInfo{},
		})
		return
	}

	// 调用MCP搜索POI
	pois, err := amapService.SearchPOI(c.Request.Context(), req.Keywords, req.City, req.CityLimit)
	if err != nil {
		logger.Warn("POI搜索失败", "error", err)
		c.JSON(http.StatusOK, models.POISearchResponse{
			Success: true,
			Message: fmt.Sprintf("POI搜索失败: %v", err),
			Data:    []models.POIInfo{},
		})
		return
	}

	c.JSON(http.StatusOK, models.POISearchResponse{
		Success: true,
		Message: fmt.Sprintf("POI搜索完成，找到%d个结果", len(pois)),
		Data:    pois,
	})
}
