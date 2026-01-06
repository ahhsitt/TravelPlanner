// Package handlers 提供HTTP请求处理器
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ahhsitt/travel-planner/internal/models"
)

// HealthCheck 处理 /health 端点的健康检查请求
func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, models.HealthResponse{
		Status:  "healthy",
		Service: "TravelPlanner API",
		Version: "1.0.0",
	})
}
