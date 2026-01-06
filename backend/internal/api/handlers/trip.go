package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ahhsitt/travel-planner/internal/agents"
	"github.com/ahhsitt/travel-planner/internal/logger"
	"github.com/ahhsitt/travel-planner/internal/models"
)

// PlanTrip 处理 POST /api/trip/plan 请求，生成旅行计划
func PlanTrip(c *gin.Context) {
	var req models.TripRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success:   false,
			Message:   fmt.Sprintf("请求参数无效: %v", err),
			ErrorCode: "INVALID_REQUEST",
		})
		return
	}

	logger.Info("收到旅行规划请求",
		"city", req.City,
		"start_date", req.StartDate,
		"end_date", req.EndDate,
		"travel_days", req.TravelDays,
	)

	// 获取旅行规划器
	planner, err := agents.GetTripPlanner()
	if err != nil {
		logger.Error("获取Agent失败", "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Success:   false,
			Message:   fmt.Sprintf("初始化规划器失败: %v", err),
			ErrorCode: "PLANNER_INIT_ERROR",
		})
		return
	}

	// 生成旅行计划
	logger.Info("开始生成旅行计划")
	tripPlan, err := planner.PlanTrip(&req)
	if err != nil {
		logger.Error("生成旅行计划失败", "error", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Success:   false,
			Message:   fmt.Sprintf("生成旅行计划失败: %v", err),
			ErrorCode: "PLAN_GENERATION_ERROR",
		})
		return
	}

	logger.Info("旅行计划生成成功")

	c.JSON(http.StatusOK, models.TripPlanResponse{
		Success: true,
		Message: "旅行计划生成成功",
		Data:    tripPlan,
	})
}

// TripHealthCheck 处理 GET /api/trip/health 请求，检查旅行规划服务健康状态
func TripHealthCheck(c *gin.Context) {
	planner, err := agents.GetTripPlanner()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, models.ErrorResponse{
			Success:   false,
			Message:   fmt.Sprintf("服务不可用: %v", err),
			ErrorCode: "SERVICE_UNAVAILABLE",
		})
		return
	}

	c.JSON(http.StatusOK, models.HealthResponse{
		Status:     "healthy",
		Service:    "trip-planner",
		Version:    "1.0.0",
		AgentName:  planner.Name(),
		ToolsCount: planner.ToolsCount(),
	})
}
