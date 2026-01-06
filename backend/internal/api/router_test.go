package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ahhsitt/travel-planner/internal/config"
)

// TestSetupRouter 测试路由设置
func TestSetupRouter(t *testing.T) {
	cfg := &config.Config{
		Host:        "0.0.0.0",
		Port:        8000,
		Debug:       true,
		CORSOrigins: []string{"http://localhost:5173"},
	}

	router := SetupRouter(cfg)

	if router == nil {
		t.Fatal("路由器不应为nil")
	}
}

// TestRootEndpoint 测试根端点
func TestRootEndpoint(t *testing.T) {
	cfg := &config.Config{
		Host:        "0.0.0.0",
		Port:        8000,
		Debug:       true,
		CORSOrigins: []string{"http://localhost:5173"},
	}

	router := SetupRouter(cfg)

	req, _ := http.NewRequest("GET", "/", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Errorf("状态码错误: 期望 %d, 实际 %d", http.StatusOK, resp.Code)
	}
}

// TestHealthEndpoint 测试健康检查端点
func TestHealthEndpoint(t *testing.T) {
	cfg := &config.Config{
		Host:        "0.0.0.0",
		Port:        8000,
		Debug:       true,
		CORSOrigins: []string{"http://localhost:5173"},
	}

	router := SetupRouter(cfg)

	req, _ := http.NewRequest("GET", "/health", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Errorf("状态码错误: 期望 %d, 实际 %d", http.StatusOK, resp.Code)
	}
}

// TestCORSMiddleware 测试CORS中间件
func TestCORSMiddleware(t *testing.T) {
	cfg := &config.Config{
		Host:        "0.0.0.0",
		Port:        8000,
		Debug:       true,
		CORSOrigins: []string{"http://localhost:5173"},
	}

	router := SetupRouter(cfg)

	req, _ := http.NewRequest("OPTIONS", "/health", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "GET")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	// 验证CORS头
	allowOrigin := resp.Header().Get("Access-Control-Allow-Origin")
	if allowOrigin != "http://localhost:5173" {
		t.Errorf("CORS Allow-Origin错误: 期望 http://localhost:5173, 实际 %s", allowOrigin)
	}
}

// TestAPIRoutes 测试API路由存在
func TestAPIRoutes(t *testing.T) {
	cfg := &config.Config{
		Host:        "0.0.0.0",
		Port:        8000,
		Debug:       true,
		CORSOrigins: []string{"http://localhost:5173"},
	}

	router := SetupRouter(cfg)

	tests := []struct {
		method string
		path   string
	}{
		{"GET", "/health"},
		{"GET", "/api/poi/search"},
		{"GET", "/api/map/weather"},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req, _ := http.NewRequest(tt.method, tt.path, nil)
			resp := httptest.NewRecorder()

			router.ServeHTTP(resp, req)

			// 404表示路由不存在，其他状态码表示路由存在
			if resp.Code == http.StatusNotFound {
				t.Errorf("路由 %s %s 不存在", tt.method, tt.path)
			}
		})
	}
}
