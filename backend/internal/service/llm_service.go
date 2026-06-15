package service

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

// LLMService 封装 DeepSeek/OpenAI 兼容的 LLM 调用
type LLMService struct {
	apiKey  string
	baseURL string
	model   string
	http    *http.Client
}

func NewLLMService() *LLMService {
	apiKey := os.Getenv("OPENAI_API_KEY")
	baseURL := os.Getenv("OPENAI_BASE_URL")
	model := os.Getenv("OPENAI_MODEL")
	if model == "" {
		model = "gpt-4o-mini"
	}
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	return &LLMService{
		apiKey:  apiKey,
		baseURL: strings.TrimRight(baseURL, "/"),
		model:   model,
		http:    &http.Client{},
	}
}

// chatRequest DeepSeek API 请求体
type chatRequest struct {
	Model       string                         `json:"model"`
	Messages    []openai.ChatCompletionMessage `json:"messages"`
	MaxTokens   int                            `json:"max_tokens,omitempty"`
	Stream      bool                           `json:"stream,omitempty"`
	Temperature float32                        `json:"temperature,omitempty"`
	Tools       []openai.Tool                  `json:"tools,omitempty"`
	Thinking    *ThinkingConfig                `json:"thinking,omitempty"`
}

// ThinkingConfig 控制 DeepSeek 思考模式
type ThinkingConfig struct {
	Type string `json:"type"` // "enabled" 或 "disabled"
}

func (s *LLMService) buildReq(messages []openai.ChatCompletionMessage, maxTokens int, tools []openai.Tool, stream bool) chatRequest {
	req := chatRequest{
		Model:     s.model,
		Messages:  messages,
		MaxTokens: maxTokens,
		Stream:    stream,
	}
	if len(tools) > 0 {
		req.Tools = tools
	}
	// 关闭思考模式
	req.Thinking = &ThinkingConfig{Type: "disabled"}
	return req
}

func (s *LLMService) post(req chatRequest) ([]byte, error) {
	bodyBytes, _ := json.Marshal(req)
	url := s.baseURL + "/chat/completions"

	httpReq, err := http.NewRequestWithContext(context.Background(), "POST", url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+s.apiKey)

	resp, err := s.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api error status=%d body=%s", resp.StatusCode, string(data))
	}
	return data, nil
}

// SimpleChat 单轮对话（记忆总结用）
func (s *LLMService) SimpleChat(prompt string) (string, error) {
	msgs := []openai.ChatCompletionMessage{{Role: openai.ChatMessageRoleUser, Content: prompt}}
	req := s.buildReq(msgs, 500, nil, false)
	data, err := s.post(req)
	if err != nil {
		return "", err
	}
	var resp openai.ChatCompletionResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", fmt.Errorf("parse response: %w", err)
	}
	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response")
	}
	return resp.Choices[0].Message.Content, nil
}

// ChatWithTools 带工具调用的对话
func (s *LLMService) ChatWithTools(systemPrompt string, messages []openai.ChatCompletionMessage, tools []openai.Tool) (openai.ChatCompletionResponse, error) {
	fullMsgs := append([]openai.ChatCompletionMessage{
		{Role: openai.ChatMessageRoleSystem, Content: systemPrompt},
	}, messages...)

	req := s.buildReq(fullMsgs, 1024, tools, false) // max_tokens=1024 给工具调用留空间
	data, err := s.post(req)
	if err != nil {
		return openai.ChatCompletionResponse{}, err
	}

	var resp openai.ChatCompletionResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return openai.ChatCompletionResponse{}, fmt.Errorf("parse response: %w", err)
	}
	return resp, nil
}

// ChatStream 流式对话（手动 SSE 解析以支持 extra_body）
func (s *LLMService) ChatStream(systemPrompt string, messages []openai.ChatCompletionMessage, onChunk func(string)) (string, error) {
	fullMsgs := append([]openai.ChatCompletionMessage{
		{Role: openai.ChatMessageRoleSystem, Content: systemPrompt},
	}, messages...)

	req := s.buildReq(fullMsgs, 0, nil, true)
	bodyBytes, _ := json.Marshal(req)
	url := s.baseURL + "/chat/completions"

	httpReq, err := http.NewRequestWithContext(context.Background(), "POST", url, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+s.apiKey)

	resp, err := s.http.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("http stream: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("stream error status=%d body=%s", resp.StatusCode, string(data))
	}

	var full string
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()

		// SSE 格式: data: {...}
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		jsonStr := strings.TrimPrefix(line, "data: ")

		// 结束标记
		if jsonStr == "[DONE]" {
			break
		}

		var chunk struct {
			Choices []struct {
				Delta struct {
					Content         string `json:"content"`
					ReasoningContent string `json:"reasoning_content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(jsonStr), &chunk); err != nil {
			continue
		}

		for _, choice := range chunk.Choices {
			// 跳过 reasoning_content（思考过程），只取 content
			content := choice.Delta.Content
			if content == "" {
				continue
			}
			full += content
			onChunk(content)
		}
	}

	log.Printf("[llm] stream response length: %d chars", len(full))
	return full, nil
}
