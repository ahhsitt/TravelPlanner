package config

import (
	"os"
	"testing"
)

// TestLoad 测试配置加载
func TestLoad(t *testing.T) {
	// 设置测试环境变量
	os.Setenv("PORT", "9000")
	os.Setenv("DEBUG", "true")
	os.Setenv("AMAP_API_KEY", "test-amap-key")
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("DEBUG")
		os.Unsetenv("AMAP_API_KEY")
	}()

	// 重置全局配置
	cfg = nil

	config, err := Load()
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	if config.Port != 9000 {
		t.Errorf("端口配置错误: 期望 9000, 实际 %d", config.Port)
	}

	if !config.Debug {
		t.Error("Debug模式配置错误: 期望 true")
	}

	if config.AmapAPIKey != "test-amap-key" {
		t.Errorf("高德API密钥配置错误: 期望 test-amap-key, 实际 %s", config.AmapAPIKey)
	}
}

// TestLoadDefaults 测试默认配置值
func TestLoadDefaults(t *testing.T) {
	// 清除环境变量
	os.Unsetenv("PORT")
	os.Unsetenv("DEBUG")
	os.Unsetenv("HOST")

	// 重置全局配置
	cfg = nil

	config, err := Load()
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	if config.Port != 8000 {
		t.Errorf("默认端口错误: 期望 8000, 实际 %d", config.Port)
	}

	if config.Host != "0.0.0.0" {
		t.Errorf("默认主机错误: 期望 0.0.0.0, 实际 %s", config.Host)
	}

	if config.Debug {
		t.Error("默认Debug模式错误: 期望 false")
	}
}

// TestGet 测试单例获取
func TestGet(t *testing.T) {
	// 重置全局配置
	cfg = nil

	config1 := Get()
	config2 := Get()

	if config1 != config2 {
		t.Error("Get()应返回相同的配置实例")
	}
}

// TestValidate 测试配置验证
func TestValidate(t *testing.T) {
	tests := []struct {
		name      string
		config    *Config
		expectErr bool
	}{
		{
			name: "有效配置",
			config: &Config{
				AmapAPIKey: "test-key",
			},
			expectErr: false,
		},
		{
			name: "缺少高德API密钥",
			config: &Config{
				AmapAPIKey: "",
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.expectErr && err == nil {
				t.Error("期望验证失败，但成功了")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("期望验证成功，但失败了: %v", err)
			}
		})
	}
}

// TestGetEnvWithFallback 测试环境变量回退
func TestGetEnvWithFallback(t *testing.T) {
	// 设置主环境变量
	os.Setenv("PRIMARY_VAR", "primary-value")
	defer os.Unsetenv("PRIMARY_VAR")

	result := getEnvWithFallback("PRIMARY_VAR", "FALLBACK_VAR", "default")
	if result != "primary-value" {
		t.Errorf("期望 primary-value, 实际 %s", result)
	}

	// 测试回退
	os.Unsetenv("PRIMARY_VAR")
	os.Setenv("FALLBACK_VAR", "fallback-value")
	defer os.Unsetenv("FALLBACK_VAR")

	result = getEnvWithFallback("PRIMARY_VAR", "FALLBACK_VAR", "default")
	if result != "fallback-value" {
		t.Errorf("期望 fallback-value, 实际 %s", result)
	}

	// 测试默认值
	os.Unsetenv("FALLBACK_VAR")
	result = getEnvWithFallback("PRIMARY_VAR", "FALLBACK_VAR", "default")
	if result != "default" {
		t.Errorf("期望 default, 实际 %s", result)
	}
}

// TestGetEnvSlice 测试切片环境变量解析
func TestGetEnvSlice(t *testing.T) {
	os.Setenv("TEST_SLICE", "http://localhost:3000, http://localhost:5173")
	defer os.Unsetenv("TEST_SLICE")

	result := getEnvSlice("TEST_SLICE", []string{})
	if len(result) != 2 {
		t.Errorf("期望2个元素，实际 %d", len(result))
	}

	if result[0] != "http://localhost:3000" {
		t.Errorf("第一个元素错误: %s", result[0])
	}
}

// TestMaskString 测试字符串遮蔽
func TestMaskString(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", "(未设置)"},
		{"short", "****"},
		{"1234567890abcdef", "1234****cdef"},
	}

	for _, tt := range tests {
		result := maskString(tt.input)
		if result != tt.expected {
			t.Errorf("maskString(%q) = %q, 期望 %q", tt.input, result, tt.expected)
		}
	}
}
