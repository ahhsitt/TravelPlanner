package handlers

import (
	"net/http"
	"strconv"

	"github.com/ahhsitt/travel-planner/internal/models"
	"github.com/ahhsitt/travel-planner/internal/services"
	"github.com/gin-gonic/gin"
)

// SearchPhotos 搜索图片
// GET /api/photos/search?q=<query>&limit=<n>
func SearchPhotos(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success: false,
			Message: "缺少查询参数 q",
		})
		return
	}

	limit := 5
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	svc := services.GetUnsplashService()
	photos, err := svc.SearchPhotos(query, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Success: false,
			Message: "图片搜索失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Success: true,
		Message: "搜索成功",
		Data:    photos,
	})
}
