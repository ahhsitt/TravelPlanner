package services

import (
	"testing"
)

// TestExtractResultContent 测试从MCP结果中提取内容
func TestExtractResultContent(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "纯JSON对象",
			input:    `{"id": "123", "name": "test"}`,
			expected: `{"id": "123", "name": "test"}`,
		},
		{
			name:     "带前缀的JSON对象",
			input:    `工具 'maps_text_search' 执行结果:\n{"id": "123", "name": "test"}`,
			expected: `{"id": "123", "name": "test"}`,
		},
		{
			name:     "纯JSON数组",
			input:    `[{"id": "1"}, {"id": "2"}]`,
			expected: `[{"id": "1"}, {"id": "2"}]`,
		},
		{
			name:     "带前缀的JSON数组",
			input:    `工具 'maps_weather' 执行结果:\n[{"date": "2024-01-15"}]`,
			expected: `[{"date": "2024-01-15"}]`,
		},
		{
			name:     "普通文本",
			input:    "没有JSON内容",
			expected: "没有JSON内容",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractResultContent(tt.input)
			if result != tt.expected {
				t.Errorf("extractResultContent() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// TestParsePOIResult 测试POI结果解析
func TestParsePOIResult(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected int
	}{
		{
			name:     "空内容",
			content:  "",
			expected: 0,
		},
		{
			name: "有效的POI数组",
			content: `[
				{"id": "B0FFFAB6J2", "name": "故宫博物院", "type": "景点", "address": "北京市东城区", "location": "116.397128,39.916527"},
				{"id": "B0FFF5V8Q1", "name": "天安门广场", "type": "景点", "address": "北京市东城区", "location": "116.391000,39.906000"}
			]`,
			expected: 2,
		},
		{
			name: "带前缀的POI结果",
			content: `工具 'maps_text_search' 执行结果:
[{"id": "B0FFFAB6J2", "name": "故宫博物院", "type": "景点", "address": "北京市东城区", "location": "116.397128,39.916527"}]`,
			expected: 1,
		},
		{
			name: "包装的POI对象",
			content: `{
				"pois": [
					{"id": "B0FFFAB6J2", "name": "故宫博物院", "type": "景点", "address": "北京市东城区", "location": "116.397128,39.916527"}
				]
			}`,
			expected: 1,
		},
		{
			name:     "无效JSON",
			content:  "invalid json",
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pois, err := parsePOIResult(tt.content)
			if err != nil {
				t.Errorf("parsePOIResult() error = %v", err)
				return
			}
			if len(pois) != tt.expected {
				t.Errorf("parsePOIResult() got %d POIs, want %d", len(pois), tt.expected)
			}
		})
	}
}

// TestParseWeatherResult 测试天气结果解析
func TestParseWeatherResult(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected int
	}{
		{
			name:     "空内容",
			content:  "",
			expected: 0,
		},
		{
			name: "有效的天气数组",
			content: `[
				{"date": "2024-01-15", "dayweather": "晴", "nightweather": "多云", "daytemp": "5", "nighttemp": "-3", "daywind": "北风", "daypower": "1-3级"}
			]`,
			expected: 1,
		},
		{
			name: "包装的天气对象",
			content: `{
				"forecasts": [
					{"date": "2024-01-15", "dayweather": "晴", "nightweather": "多云", "daytemp": "5", "nighttemp": "-3"}
				]
			}`,
			expected: 1,
		},
		{
			name: "casts格式",
			content: `{
				"casts": [
					{"date": "2024-01-15", "dayweather": "晴", "nightweather": "多云", "daytemp": "5", "nighttemp": "-3"}
				]
			}`,
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			weather, err := parseWeatherResult(tt.content)
			if err != nil {
				t.Errorf("parseWeatherResult() error = %v", err)
				return
			}
			if len(weather) != tt.expected {
				t.Errorf("parseWeatherResult() got %d items, want %d", len(weather), tt.expected)
			}
		})
	}
}

// TestParseRouteResult 测试路线结果解析
func TestParseRouteResult(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		routeType   string
		expectRoute bool
	}{
		{
			name:        "空内容",
			content:     "",
			routeType:   "walking",
			expectRoute: false,
		},
		{
			name:        "有效的路线数据",
			content:     `{"distance": "1500", "duration": "1200"}`,
			routeType:   "walking",
			expectRoute: true,
		},
		{
			name: "嵌套路线数据",
			content: `{
				"route": {
					"paths": [{"distance": "2000", "duration": "1800"}]
				}
			}`,
			routeType:   "driving",
			expectRoute: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			route, err := parseRouteResult(tt.content, tt.routeType)
			if err != nil {
				t.Errorf("parseRouteResult() error = %v", err)
				return
			}
			if tt.expectRoute && route == nil {
				t.Error("parseRouteResult() expected route, got nil")
			}
			if !tt.expectRoute && route != nil {
				t.Errorf("parseRouteResult() expected nil, got route")
			}
			if route != nil && route.RouteType != tt.routeType {
				t.Errorf("parseRouteResult() RouteType = %s, want %s", route.RouteType, tt.routeType)
			}
		})
	}
}

// TestParsePOIDetailResult 测试POI详情解析
func TestParsePOIDetailResult(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		expectPOI bool
		expectErr bool
	}{
		{
			name:      "空内容",
			content:   "",
			expectPOI: false,
			expectErr: false,
		},
		{
			name:      "有效的POI详情",
			content:   `{"id": "B0FFFAB6J2", "name": "故宫博物院", "type": "景点", "address": "北京市东城区", "location": "116.397128,39.916527"}`,
			expectPOI: true,
			expectErr: false,
		},
		{
			name:      "无效JSON",
			content:   "invalid json",
			expectPOI: false,
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			poi, err := parsePOIDetailResult(tt.content)
			if (err != nil) != tt.expectErr {
				t.Errorf("parsePOIDetailResult() error = %v, expectErr %v", err, tt.expectErr)
				return
			}
			if tt.expectPOI && poi == nil {
				t.Error("parsePOIDetailResult() expected POI, got nil")
			}
			if !tt.expectPOI && poi != nil {
				t.Error("parsePOIDetailResult() expected nil, got POI")
			}
		})
	}
}

// TestParseGeoResult 测试地理编码结果解析
func TestParseGeoResult(t *testing.T) {
	tests := []struct {
		name           string
		content        string
		expectLocation bool
		expectErr      bool
	}{
		{
			name:           "空内容",
			content:        "",
			expectLocation: false,
			expectErr:      false,
		},
		{
			name:           "有效的坐标",
			content:        `{"location": "116.397128,39.916527"}`,
			expectLocation: true,
			expectErr:      false,
		},
		{
			name:           "空坐标",
			content:        `{"location": ""}`,
			expectLocation: false,
			expectErr:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			loc, err := parseGeoResult(tt.content)
			if (err != nil) != tt.expectErr {
				t.Errorf("parseGeoResult() error = %v, expectErr %v", err, tt.expectErr)
				return
			}
			if tt.expectLocation && loc == nil {
				t.Error("parseGeoResult() expected location, got nil")
			}
			if !tt.expectLocation && loc != nil {
				t.Error("parseGeoResult() expected nil, got location")
			}
		})
	}
}

// TestParsePOILocation 测试POI坐标解析
func TestParsePOILocation(t *testing.T) {
	content := `[{"id": "1", "name": "Test", "type": "景点", "address": "Test Address", "location": "116.397128,39.916527"}]`
	pois, _ := parsePOIResult(content)

	if len(pois) != 1 {
		t.Fatalf("Expected 1 POI, got %d", len(pois))
	}

	poi := pois[0]
	expectedLng := 116.397128
	expectedLat := 39.916527

	if poi.Location.Longitude != expectedLng {
		t.Errorf("Longitude = %f, want %f", poi.Location.Longitude, expectedLng)
	}
	if poi.Location.Latitude != expectedLat {
		t.Errorf("Latitude = %f, want %f", poi.Location.Latitude, expectedLat)
	}
}

// TestParseWeatherTemperature 测试天气温度解析
func TestParseWeatherTemperature(t *testing.T) {
	content := `[{"date": "2024-01-15", "dayweather": "晴", "nightweather": "多云", "daytemp": "25", "nighttemp": "15", "daywind": "南风", "daypower": "1-3级"}]`
	weather, _ := parseWeatherResult(content)

	if len(weather) != 1 {
		t.Fatalf("Expected 1 weather info, got %d", len(weather))
	}

	w := weather[0]
	if w.DayTemp != 25 {
		t.Errorf("DayTemp = %d, want 25", w.DayTemp)
	}
	if w.NightTemp != 15 {
		t.Errorf("NightTemp = %d, want 15", w.NightTemp)
	}
	if w.WindDirection != "南风" {
		t.Errorf("WindDirection = %s, want 南风", w.WindDirection)
	}
}

// TestParseRouteDescription 测试路线描述生成
func TestParseRouteDescription(t *testing.T) {
	content := `{"distance": "1500", "duration": "1200"}`
	route, _ := parseRouteResult(content, "walking")

	if route == nil {
		t.Fatal("Expected route, got nil")
	}

	if route.Distance != 1500 {
		t.Errorf("Distance = %f, want 1500", route.Distance)
	}
	if route.Duration != 1200 {
		t.Errorf("Duration = %d, want 1200", route.Duration)
	}
	expectedDesc := "距离1.5公里，预计20分钟"
	if route.Description != expectedDesc {
		t.Errorf("Description = %s, want %s", route.Description, expectedDesc)
	}
}
