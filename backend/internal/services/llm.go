// Package services 提供外部服务集成功能
package services

import (
	"context"
	"fmt"
	"sync"

	"github.com/ahhsitt/helloagents-go/pkg/core/llm"
	"github.com/ahhsitt/helloagents-go/pkg/core/message"
	"github.com/ahhsitt/travel-planner/internal/logger"
)

var (
	llmProvider llm.Provider
	llmOnce     sync.Once
	llmErr      error
)

// GetLLM 返回单例的LLM提供者实例
// 使用框架的 Factory.AutoDetect() 自动检测可用的 LLM 提供商
// 支持的环境变量：
//   - OPENAI_API_KEY, OPENAI_MODEL, OPENAI_BASE_URL
//   - DEEPSEEK_API_KEY, DEEPSEEK_MODEL
//   - QWEN_API_KEY, QWEN_MODEL
//   - OLLAMA_BASE_URL, OLLAMA_MODEL
//   - VLLM_BASE_URL, VLLM_MODEL
func GetLLM() (llm.Provider, error) {
	llmOnce.Do(func() {
		factory := llm.NewFactory()

		// 使用框架的自动检测功能
		provider, err := factory.AutoDetect()
		if err != nil {
			llmErr = fmt.Errorf("LLM 初始化失败: %w", err)
			return
		}

		llmProvider = provider
		logger.Info("LLM服务初始化成功", "provider", provider.Name(), "model", provider.Model())
	})

	return llmProvider, llmErr
}

// ResetLLM 重置LLM提供者（用于测试）
func ResetLLM() {
	llmOnce = sync.Once{}
	if llmProvider != nil {
		llmProvider.Close()
	}
	llmProvider = nil
	llmErr = nil
}

// SimpleLLMCall 执行简单的LLM调用（不使用Agent）
func SimpleLLMCall(ctx context.Context, prompt string) (string, error) {
	provider, err := GetLLM()
	if err != nil {
		return "", err
	}

	req := llm.Request{
		Messages: []message.Message{
			{Role: message.RoleUser, Content: prompt},
		},
	}

	response, err := provider.Generate(ctx, req)
	if err != nil {
		return "", fmt.Errorf("LLM调用失败: %w", err)
	}

	return response.Content, nil
}

// GetLLMInfo 获取当前LLM提供商信息
func GetLLMInfo() (name, model string, err error) {
	provider, err := GetLLM()
	if err != nil {
		return "", "", err
	}
	return provider.Name(), provider.Model(), nil
}
