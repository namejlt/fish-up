package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"stock-analyzer/internal/config"
	"time"
)

type LLMProvider interface {
	Chat(ctx context.Context, messages []Message) (string, error)
	Name() string
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature"`
	MaxTokens   int       `json:"max_tokens"`
}

type ChatResponse struct {
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

type Choice struct {
	Message Message `json:"message"`
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type OpenAIProvider struct {
	apiKey  string
	baseURL string
	model   string
}

func NewOpenAIProvider(cfg *config.LLMConfig) *OpenAIProvider {
	baseURL := cfg.OpenAIURL
	if baseURL == "" {
		baseURL = "https://api.openai.com"
	}
	return &OpenAIProvider{
		apiKey:  cfg.OpenAIKey,
		baseURL: baseURL,
		model:   cfg.Model,
	}
}

func (p *OpenAIProvider) Name() string {
	return "openai"
}

func (p *OpenAIProvider) Chat(ctx context.Context, messages []Message) (string, error) {
	url := fmt.Sprintf("%s/v1/chat/completions", p.baseURL)

	reqBody := ChatRequest{
		Model:       p.model,
		Messages:    messages,
		Temperature: 0.7,
		MaxTokens:   4000,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", p.apiKey))

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API returned non-200 status: %d, body: %s", resp.StatusCode, string(body))
	}

	var chatResp ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to decode response: %w, body: %s", err, string(body))
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("no response from model")
	}

	return chatResp.Choices[0].Message.Content, nil
}

type ClaudeProvider struct {
	apiKey  string
	baseURL string
	model   string
}

func NewClaudeProvider(cfg *config.LLMConfig) *ClaudeProvider {
	baseURL := cfg.ClaudeURL
	if baseURL == "" {
		baseURL = "https://api.anthropic.com"
	}
	return &ClaudeProvider{
		apiKey:  cfg.ClaudeKey,
		baseURL: baseURL,
		model:   "claude-3-sonnet-20240229",
	}
}

func (p *ClaudeProvider) Name() string {
	return "claude"
}

func (p *ClaudeProvider) Chat(ctx context.Context, messages []Message) (string, error) {
	url := fmt.Sprintf("%s/v1/messages", p.baseURL)

	systemPrompt := "你是一位资深的A股股票分析师，专注于国企央企的价值投资分析。"
	var userContent string
	for _, m := range messages {
		if m.Role == "user" {
			userContent = m.Content
			break
		}
	}

	reqBody := map[string]interface{}{
		"model": p.model,
		"messages": []map[string]string{
			{"role": "user", "content": userContent},
		},
		"system":     systemPrompt,
		"max_tokens": 4000,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if content, ok := result["content"].([]interface{}); ok {
		if len(content) > 0 {
			if block, ok := content[0].(map[string]interface{}); ok {
				if text, ok := block["text"].(string); ok {
					return text, nil
				}
			}
		}
	}

	return "", fmt.Errorf("no response from model")
}

type LLMManager struct {
	providers map[string]LLMProvider
	current   LLMProvider
}

func NewLLMManager(cfg *config.LLMConfig) *LLMManager {
	manager := &LLMManager{
		providers: make(map[string]LLMProvider),
	}

	if cfg.Provider == "openai" && cfg.OpenAIKey != "" {
		manager.providers["openai"] = NewOpenAIProvider(cfg)
		manager.current = manager.providers["openai"]
	}

	if cfg.Provider == "claude" && cfg.ClaudeKey != "" {
		manager.providers["claude"] = NewClaudeProvider(cfg)
		if manager.current == nil {
			manager.current = manager.providers["claude"]
		}
	}

	if manager.current == nil {
		manager.current = &MockProvider{}
	}

	return manager
}

func (m *LLMManager) Chat(ctx context.Context, messages []Message) (string, error) {
	return m.current.Chat(ctx, messages)
}

func (m *LLMManager) UseProvider(name string) error {
	provider, ok := m.providers[name]
	if !ok {
		return fmt.Errorf("provider %s not found", name)
	}
	m.current = provider
	return nil
}

func (m *LLMManager) AvailableProviders() []string {
	var names []string
	for name := range m.providers {
		names = append(names, name)
	}
	return names
}

type MockProvider struct{}

func (p *MockProvider) Name() string {
	return "mock"
}

func (p *MockProvider) Chat(ctx context.Context, messages []Message) (string, error) {
	return "这是一个模拟响应。在生产环境中，请配置真实的大模型API密钥。", nil
}
