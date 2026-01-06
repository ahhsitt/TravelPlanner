// Package config 提供旅行规划应用的配置管理功能
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/ahhsitt/travel-planner/internal/logger"
	"github.com/joho/godotenv"
)

// Config 保存所有应用配置
type Config struct {
	// 服务器设置
	Host  string
	Port  int
	Debug bool

	// CORS设置
	CORSOrigins []string

	// 高德地图API设置
	AmapAPIKey string

	// Unsplash设置
	UnsplashAccessKey string

	// 日志设置
	LogLevel      string
	LogFile       string
	LogMaxSize    int // MB
	LogMaxBackups int
}

// 全局配置实例
var cfg *Config

// Load 从环境变量读取配置
func Load() (*Config, error) {
	// 尝试加载.env文件（找不到时忽略错误）
	_ = godotenv.Load()

	cfg = &Config{
		Host:              getEnv("HOST", "0.0.0.0"),
		Port:              getEnvInt("PORT", 8000),
		Debug:             getEnvBool("DEBUG", false),
		CORSOrigins:       getEnvSlice("CORS_ORIGINS", []string{"http://localhost:5173", "http://localhost:3000"}),
		AmapAPIKey:        getEnv("AMAP_API_KEY", ""),
		UnsplashAccessKey: getEnv("UNSPLASH_ACCESS_KEY", ""),
		LogLevel:          getEnv("LOG_LEVEL", "INFO"),
		LogFile:           getEnv("LOG_FILE", ""),
		LogMaxSize:        getEnvInt("LOG_MAX_SIZE", 50),
		LogMaxBackups:     getEnvInt("LOG_MAX_BACKUPS", 2),
	}

	return cfg, nil
}

// Get 返回当前配置实例
func Get() *Config {
	if cfg == nil {
		cfg, _ = Load()
	}
	return cfg
}

// Validate 检查所有必需的配置值是否已设置
func (c *Config) Validate() error {
	var errors []string

	if c.AmapAPIKey == "" {
		errors = append(errors, "AMAP_API_KEY 未配置")
	}

	// LLM 配置由框架自动检测，这里只做提示
	if !hasAnyLLMConfig() {
		logger.Warn("未检测到 LLM 配置，请设置以下环境变量之一: OPENAI_API_KEY, DEEPSEEK_API_KEY, QWEN_API_KEY, OLLAMA_BASE_URL")
	}

	if len(errors) > 0 {
		return fmt.Errorf("配置错误:\n  - %s", strings.Join(errors, "\n  - "))
	}

	return nil
}

// hasAnyLLMConfig 检查是否有任何 LLM 配置
func hasAnyLLMConfig() bool {
	keys := []string{
		"OPENAI_API_KEY",
		"DEEPSEEK_API_KEY",
		"QWEN_API_KEY",
		"OLLAMA_BASE_URL",
		"VLLM_BASE_URL",
	}
	for _, key := range keys {
		if os.Getenv(key) != "" {
			return true
		}
	}
	return false
}

// Print 显示当前配置（敏感值会被遮蔽）
func (c *Config) Print() {
	logger.Info("配置信息",
		"host", c.Host,
		"port", c.Port,
		"debug", c.Debug,
		"cors_origins", c.CORSOrigins,
		"amap_api_key", maskString(c.AmapAPIKey),
		"unsplash_key", maskString(c.UnsplashAccessKey),
		"log_level", c.LogLevel,
		"log_file", c.LogFile,
		"log_max_size_mb", c.LogMaxSize,
		"log_max_backups", c.LogMaxBackups,
	)

	// 显示 LLM 配置状态
	llmConfigs := []struct {
		name   string
		keyEnv string
	}{
		{"OpenAI", "OPENAI_API_KEY"},
		{"DeepSeek", "DEEPSEEK_API_KEY"},
		{"Qwen", "QWEN_API_KEY"},
		{"Ollama", "OLLAMA_BASE_URL"},
		{"vLLM", "VLLM_BASE_URL"},
	}
	for _, cfg := range llmConfigs {
		if val := os.Getenv(cfg.keyEnv); val != "" {
			logger.Info("LLM 配置", "provider", cfg.name, "key", maskString(val))
		}
	}
}

// 辅助函数

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvWithFallback(primary, fallback, defaultValue string) string {
	if value := os.Getenv(primary); value != "" {
		return value
	}
	if value := os.Getenv(fallback); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return defaultValue
}

func getEnvSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		parts := strings.Split(value, ",")
		result := make([]string, 0, len(parts))
		for _, part := range parts {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				result = append(result, trimmed)
			}
		}
		return result
	}
	return defaultValue
}

func maskString(s string) string {
	if s == "" {
		return "(未设置)"
	}
	if len(s) <= 8 {
		return "****"
	}
	return s[:4] + "****" + s[len(s)-4:]
}
