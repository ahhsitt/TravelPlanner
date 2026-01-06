package models

import (
	"encoding/json"
	"testing"
)

// TestTripRequestJSON 测试TripRequest的JSON序列化/反序列化
func TestTripRequestJSON(t *testing.T) {
	req := TripRequest{
		City:           "北京",
		StartDate:      "2024-05-01",
		EndDate:        "2024-05-03",
		TravelDays:     3,
		Transportation: "公共交通",
		Accommodation:  "经济型酒店",
		Preferences:    []string{"历史文化", "美食"},
		FreeTextInput:  "想去看升旗",
	}

	// 序列化
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("JSON序列化失败: %v", err)
	}

	// 反序列化
	var decoded TripRequest
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("JSON反序列化失败: %v", err)
	}

	// 验证字段
	if decoded.City != req.City {
		t.Errorf("城市字段错误: 期望 %s, 实际 %s", req.City, decoded.City)
	}

	if decoded.TravelDays != req.TravelDays {
		t.Errorf("旅行天数字段错误: 期望 %d, 实际 %d", req.TravelDays, decoded.TravelDays)
	}

	if len(decoded.Preferences) != len(req.Preferences) {
		t.Errorf("偏好数量错误: 期望 %d, 实际 %d", len(req.Preferences), len(decoded.Preferences))
	}
}

// TestLocationJSON 测试Location的JSON序列化
func TestLocationJSON(t *testing.T) {
	loc := Location{
		Longitude: 116.397128,
		Latitude:  39.916527,
	}

	data, err := json.Marshal(loc)
	if err != nil {
		t.Fatalf("JSON序列化失败: %v", err)
	}

	var decoded Location
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("JSON反序列化失败: %v", err)
	}

	if decoded.Longitude != loc.Longitude {
		t.Errorf("经度错误: 期望 %f, 实际 %f", loc.Longitude, decoded.Longitude)
	}

	if decoded.Latitude != loc.Latitude {
		t.Errorf("纬度错误: 期望 %f, 实际 %f", loc.Latitude, decoded.Latitude)
	}
}

// TestAttractionJSON 测试Attraction的JSON序列化
func TestAttractionJSON(t *testing.T) {
	attraction := Attraction{
		Name:          "故宫博物院",
		Address:       "北京市东城区景山前街4号",
		Location:      Location{Longitude: 116.397128, Latitude: 39.916527},
		VisitDuration: 180,
		Description:   "中国明清两代的皇家宫殿",
		Category:      "历史文化",
		TicketPrice:   60,
	}

	data, err := json.Marshal(attraction)
	if err != nil {
		t.Fatalf("JSON序列化失败: %v", err)
	}

	var decoded Attraction
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("JSON反序列化失败: %v", err)
	}

	if decoded.Name != attraction.Name {
		t.Errorf("名称错误: 期望 %s, 实际 %s", attraction.Name, decoded.Name)
	}

	if decoded.VisitDuration != attraction.VisitDuration {
		t.Errorf("游览时长错误: 期望 %d, 实际 %d", attraction.VisitDuration, decoded.VisitDuration)
	}
}

// TestDayPlanJSON 测试DayPlan的JSON序列化
func TestDayPlanJSON(t *testing.T) {
	dayPlan := DayPlan{
		Date:           "2024-05-01",
		DayIndex:       1,
		Description:    "第一天：故宫-天安门",
		Transportation: "步行",
		Accommodation:  "经济型酒店",
		Attractions: []Attraction{
			{
				Name:          "故宫",
				Address:       "北京市东城区",
				VisitDuration: 180,
			},
		},
		Meals: []Meal{
			{Type: "breakfast", Name: "老北京早点", EstimatedCost: 30},
			{Type: "lunch", Name: "烤鸭", EstimatedCost: 150},
		},
	}

	data, err := json.Marshal(dayPlan)
	if err != nil {
		t.Fatalf("JSON序列化失败: %v", err)
	}

	var decoded DayPlan
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("JSON反序列化失败: %v", err)
	}

	if len(decoded.Attractions) != 1 {
		t.Errorf("景点数量错误: 期望 1, 实际 %d", len(decoded.Attractions))
	}

	if len(decoded.Meals) != 2 {
		t.Errorf("餐饮数量错误: 期望 2, 实际 %d", len(decoded.Meals))
	}
}

// TestTripPlanJSON 测试完整TripPlan的JSON序列化
func TestTripPlanJSON(t *testing.T) {
	tripPlan := TripPlan{
		City:      "北京",
		StartDate: "2024-05-01",
		EndDate:   "2024-05-03",
		Days: []DayPlan{
			{
				Date:        "2024-05-01",
				DayIndex:    1,
				Description: "第一天行程",
			},
		},
		WeatherInfo: []WeatherInfo{
			{
				Date:       "2024-05-01",
				DayWeather: "晴",
				DayTemp:    25,
				NightTemp:  15,
			},
		},
		OverallSuggestions: "建议携带防晒用品",
		Budget: &Budget{
			TotalAttractions:    200,
			TotalHotels:         600,
			TotalMeals:          300,
			TotalTransportation: 100,
			Total:               1200,
		},
	}

	data, err := json.Marshal(tripPlan)
	if err != nil {
		t.Fatalf("JSON序列化失败: %v", err)
	}

	var decoded TripPlan
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("JSON反序列化失败: %v", err)
	}

	if decoded.City != tripPlan.City {
		t.Errorf("城市错误: 期望 %s, 实际 %s", tripPlan.City, decoded.City)
	}

	if decoded.Budget == nil {
		t.Error("预算不应为nil")
	} else if decoded.Budget.Total != 1200 {
		t.Errorf("总预算错误: 期望 1200, 实际 %d", decoded.Budget.Total)
	}
}

// TestResponseJSON 测试Response的JSON序列化
func TestResponseJSON(t *testing.T) {
	resp := Response{
		Success: true,
		Message: "成功",
		Data:    map[string]string{"key": "value"},
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("JSON序列化失败: %v", err)
	}

	var decoded Response
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("JSON反序列化失败: %v", err)
	}

	if !decoded.Success {
		t.Error("Success应为true")
	}
}

// TestErrorResponseJSON 测试ErrorResponse的JSON序列化
func TestErrorResponseJSON(t *testing.T) {
	resp := ErrorResponse{
		Success:   false,
		Message:   "请求参数错误",
		ErrorCode: "INVALID_REQUEST",
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("JSON序列化失败: %v", err)
	}

	// 验证JSON包含所有字段
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("JSON解析失败: %v", err)
	}

	if m["success"] != false {
		t.Error("success应为false")
	}

	if m["error_code"] != "INVALID_REQUEST" {
		t.Errorf("error_code错误: %v", m["error_code"])
	}
}
