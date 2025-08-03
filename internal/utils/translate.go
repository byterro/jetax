package utils

// 使用ollama 部署的本地模型进行翻译

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/ollama/ollama/api"
)

var Translate *TranslateService

func init() {
	var err error
	// 创建Ollama服务，使用默认地址和模型
	Translate, err = NewTranslateService("http://localhost:11434", "sakura-14b-v3.5:latest")
	if err != nil {
		panic(fmt.Sprintf("failed to create translate service: %v", err))
	}
}

// OllamaService Ollama服务封装
type OllamaService struct {
	client *api.Client // Ollama 官方客户端
}

// NewOllamaService 创建新的Ollama服务
func NewOllamaService(host string) (*OllamaService, error) {
	if host == "" {
		host = "http://localhost:11434" // 默认 Ollama 地址
	}

	// 解析URL
	u, err := url.Parse(host)
	if err != nil {
		return nil, fmt.Errorf("invalid host URL: %w", err)
	}

	// 创建HTTP客户端
	httpClient := &http.Client{
		Timeout: 300 * time.Second, // 5分钟超时
	}

	// 创建Ollama官方客户端
	client := api.NewClient(u, httpClient)

	return &OllamaService{
		client: client,
	}, nil
}

// Chat 聊天对话（非流式）
func (s *OllamaService) Chat(ctx context.Context, model string, message string) (string, error) {
	if model == "" {
		return "", fmt.Errorf("model name cannot be empty")
	}

	if message == "" {
		return "", fmt.Errorf("message cannot be empty")
	}

	// 将 string 转换为 api.Message 数组
	messages := []api.Message{
		{
			Role:    "user",
			Content: message,
		},
	}

	req := &api.ChatRequest{
		Model:    model,
		Messages: messages,
		Stream:   &[]bool{false}[0], // 非流式
	}

	var response strings.Builder

	err := s.client.Chat(ctx, req, func(resp api.ChatResponse) error {
		if resp.Message.Content != "" {
			response.WriteString(resp.Message.Content)
		}
		return nil
	})

	if err != nil {
		return "", fmt.Errorf("chat error: %w", err)
	}

	return cleanResponse(response.String()), nil
}

// TranslateService 翻译服务
type TranslateService struct {
	service   *OllamaService
	modelName string
}

// NewTranslateService 创建翻译服务
func NewTranslateService(host, modelName string) (*TranslateService, error) {
	service, err := NewOllamaService(host)
	if err != nil {
		return nil, fmt.Errorf("failed to create ollama service: %w", err)
	}

	return &TranslateService{
		service:   service,
		modelName: modelName,
	}, nil
}

// Translate 翻译文本 (不设置额外的system，使用模型内置的system)
func (ts *TranslateService) Translate(ctx context.Context, text string) (string, error) {
	if text == "" {
		return "", fmt.Errorf("text cannot be empty")
	}

	// 构建翻译提示词
	prompt := fmt.Sprintf("将下面的日文文本翻译成中文：%s", text)

	// 调用模型
	response, err := ts.service.Chat(ctx, ts.modelName, prompt)
	if err != nil {
		return "", fmt.Errorf("translation failed: %w", err)
	}
	return response, nil
}

// cleanResponse 清理响应内容，去除换行符等特殊符号
func cleanResponse(response string) string {
	// 去除首尾空白
	cleaned := strings.TrimSpace(response)

	// 去除换行符 \n
	cleaned = strings.ReplaceAll(cleaned, "\n", " ")

	// 去除回车符 \r
	cleaned = strings.ReplaceAll(cleaned, "\r", " ")

	// 去除制表符 \t
	cleaned = strings.ReplaceAll(cleaned, "\t", " ")

	// 去除多余的空格（将多个连续空格合并为一个）
	re := regexp.MustCompile(`\s+`)
	cleaned = re.ReplaceAllString(cleaned, " ")

	// 再次去除首尾空白
	cleaned = strings.TrimSpace(cleaned)

	return cleaned
}


