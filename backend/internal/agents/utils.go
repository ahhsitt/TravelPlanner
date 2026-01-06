package agents

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/ahhsitt/travel-planner/internal/models"
)

// ExtractJSON 从可能包含markdown代码块的响应中提取JSON
func ExtractJSON(response string) string {
	// 尝试从代码块中查找JSON
	patterns := []string{
		"```json\\s*([\\s\\S]*?)```",
		"```\\s*([\\s\\S]*?)```",
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(response)
		if len(matches) > 1 {
			return strings.TrimSpace(matches[1])
		}
	}

	// 尝试查找原始JSON
	start := strings.Index(response, "{")
	end := strings.LastIndex(response, "}")
	if start != -1 && end != -1 && end > start {
		return response[start : end+1]
	}

	return ""
}

// AddDays 向日期字符串添加天数（YYYY-MM-DD格式）
func AddDays(dateStr string, days int) string {
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return dateStr
	}
	return t.AddDate(0, 0, days).Format("2006-01-02")
}

// CreateFallbackPlan 当Agent失败时创建备用计划
func CreateFallbackPlan(req *models.TripRequest) *models.TripPlan {
	days := make([]models.DayPlan, req.TravelDays)

	for i := 0; i < req.TravelDays; i++ {
		days[i] = models.DayPlan{
			Date:           AddDays(req.StartDate, i),
			DayIndex:       i,
			Description:    fmt.Sprintf("第%d天行程", i+1),
			Transportation: req.Transportation,
			Accommodation:  req.Accommodation,
			Attractions: []models.Attraction{
				{
					Name:          fmt.Sprintf("%s景点%d-1", req.City, i+1),
					Address:       req.City,
					Location:      models.Location{Longitude: 116.4 + float64(i)*0.01, Latitude: 39.9 + float64(i)*0.01},
					VisitDuration: 120,
					Description:   fmt.Sprintf("这是%s的著名景点", req.City),
					Category:      "景点",
				},
				{
					Name:          fmt.Sprintf("%s景点%d-2", req.City, i+1),
					Address:       req.City,
					Location:      models.Location{Longitude: 116.41 + float64(i)*0.01, Latitude: 39.91 + float64(i)*0.01},
					VisitDuration: 90,
					Description:   fmt.Sprintf("这是%s的另一个景点", req.City),
					Category:      "景点",
				},
			},
			Meals: []models.Meal{
				{Type: "breakfast", Name: "当地特色早餐", Description: "推荐品尝当地早点", EstimatedCost: 30},
				{Type: "lunch", Name: "午餐推荐", Description: "当地特色午餐", EstimatedCost: 50},
				{Type: "dinner", Name: "晚餐推荐", Description: "当地特色晚餐", EstimatedCost: 80},
			},
		}
	}

	return &models.TripPlan{
		City:               req.City,
		StartDate:          req.StartDate,
		EndDate:            req.EndDate,
		Days:               days,
		WeatherInfo:        []models.WeatherInfo{},
		OverallSuggestions: fmt.Sprintf("这是为您规划的%s%d日游行程,建议提前查看各景点的开放时间。", req.City, req.TravelDays),
	}
}
