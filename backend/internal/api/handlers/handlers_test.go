package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ahhsitt/travel-planner/internal/models"
)

// 初始化测试模式
func init() {
	gin.SetMode(gin.TestMode)
}

// TestHealthCheck 测试健康检查接口
func TestHealthCheck(t *testing.T) {
	router := gin.New()
	router.GET("/health", HealthCheck)

	req, _ := http.NewRequest("GET", "/health", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Errorf("状态码错误: 期望 %d, 实际 %d", http.StatusOK, resp.Code)
	}

	var result models.HealthResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &result); err != nil {
		t.Fatalf("JSON解析失败: %v", err)
	}

	if result.Status != "healthy" {
		t.Errorf("状态错误: 期望 healthy, 实际 %s", result.Status)
	}

	if result.Service != "TravelPlanner API" {
		t.Errorf("服务名错误: 期望 TravelPlanner API, 实际 %s", result.Service)
	}
}

// TestSearchPOI_InvalidRequest 测试POI搜索无效请求
func TestSearchPOI_InvalidRequest(t *testing.T) {
	router := gin.New()
	router.GET("/api/poi/search", SearchPOI)

	// 缺少必填参数
	req, _ := http.NewRequest("GET", "/api/poi/search", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Errorf("状态码错误: 期望 %d, 实际 %d", http.StatusBadRequest, resp.Code)
	}

	var result models.ErrorResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &result); err != nil {
		t.Fatalf("JSON解析失败: %v", err)
	}

	if result.Success {
		t.Error("Success应为false")
	}
}

// TestSearchPOI_ValidRequest 测试POI搜索有效请求
func TestSearchPOI_ValidRequest(t *testing.T) {
	router := gin.New()
	router.GET("/api/poi/search", SearchPOI)

	req, _ := http.NewRequest("GET", "/api/poi/search?keywords=景点&city=北京", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Errorf("状态码错误: 期望 %d, 实际 %d", http.StatusOK, resp.Code)
	}

	var result models.POISearchResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &result); err != nil {
		t.Fatalf("JSON解析失败: %v", err)
	}

	if !result.Success {
		t.Error("Success应为true")
	}
}

// TestGetWeather_MissingCity 测试天气查询缺少城市参数
func TestGetWeather_MissingCity(t *testing.T) {
	router := gin.New()
	router.GET("/api/map/weather", GetWeather)

	req, _ := http.NewRequest("GET", "/api/map/weather", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Errorf("状态码错误: 期望 %d, 实际 %d", http.StatusBadRequest, resp.Code)
	}
}

// TestGetWeather_ValidRequest 测试天气查询有效请求
func TestGetWeather_ValidRequest(t *testing.T) {
	router := gin.New()
	router.GET("/api/map/weather", GetWeather)

	req, _ := http.NewRequest("GET", "/api/map/weather?city=北京", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Errorf("状态码错误: 期望 %d, 实际 %d", http.StatusOK, resp.Code)
	}

	var result models.WeatherResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &result); err != nil {
		t.Fatalf("JSON解析失败: %v", err)
	}

	if !result.Success {
		t.Error("Success应为true")
	}
}

// TestPlanRoute_InvalidRequest 测试路线规划无效请求
func TestPlanRoute_InvalidRequest(t *testing.T) {
	router := gin.New()
	router.POST("/api/map/route", PlanRoute)

	// 空请求体
	req, _ := http.NewRequest("POST", "/api/map/route", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Errorf("状态码错误: 期望 %d, 实际 %d", http.StatusBadRequest, resp.Code)
	}
}

// TestPlanRoute_ValidRequest 测试路线规划有效请求
func TestPlanRoute_ValidRequest(t *testing.T) {
	router := gin.New()
	router.POST("/api/map/route", PlanRoute)

	body := `{
		"origin_address": "天安门",
		"destination_address": "故宫",
		"origin_city": "北京",
		"destination_city": "北京"
	}`

	req, _ := http.NewRequest("POST", "/api/map/route", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Errorf("状态码错误: 期望 %d, 实际 %d", http.StatusOK, resp.Code)
	}

	var result models.RouteResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &result); err != nil {
		t.Fatalf("JSON解析失败: %v", err)
	}

	if !result.Success {
		t.Error("Success应为true")
	}
}

// TestPlanTrip_InvalidRequest 测试旅行规划无效请求
func TestPlanTrip_InvalidRequest(t *testing.T) {
	router := gin.New()
	router.POST("/api/trip/plan", PlanTrip)

	// 缺少必填字段
	body := `{"city": "北京"}`
	req, _ := http.NewRequest("POST", "/api/trip/plan", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Errorf("状态码错误: 期望 %d, 实际 %d", http.StatusBadRequest, resp.Code)
	}

	var result models.ErrorResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &result); err != nil {
		t.Fatalf("JSON解析失败: %v", err)
	}

	if result.Success {
		t.Error("Success应为false")
	}

	if result.ErrorCode != "INVALID_REQUEST" {
		t.Errorf("ErrorCode错误: 期望 INVALID_REQUEST, 实际 %s", result.ErrorCode)
	}
}
