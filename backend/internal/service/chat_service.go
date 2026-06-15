package service

import (
	"ai-chat-agent/internal/model"
	"ai-chat-agent/internal/repository"
	"encoding/json"
	"fmt"
	"log"

	openai "github.com/sashabaranov/go-openai"
	"github.com/google/uuid"
)

type ChatService struct {
	agentRepo *repository.AgentRepo
	memRepo   *repository.MemoryRepo
	promptB   *PromptBuilder
	memSvc    *MemoryService
	llm       *LLMService
}

func NewChatService(agentRepo *repository.AgentRepo, memRepo *repository.MemoryRepo,
	promptB *PromptBuilder, memSvc *MemoryService, llm *LLMService) *ChatService {
	return &ChatService{
		agentRepo: agentRepo,
		memRepo:   memRepo,
		promptB:   promptB,
		memSvc:    memSvc,
		llm:       llm,
	}
}

// Chat 普通对话（非流式）
func (s *ChatService) Chat(agentID, userID, message string) (*model.ChatResponse, error) {
	agent, err := s.agentRepo.GetByID(agentID)
	if err != nil {
		return nil, fmt.Errorf("agent not found: %w", err)
	}

	// 获取最近短期记忆
	recentMemory := s.memSvc.GetLatestShortTermMemory(agentID, userID)

	// 构建 system prompt
	systemPrompt := s.promptB.Build(agent, recentMemory, agent.Name)

	// 获取最近的对话历史（最多20条）
	recentMsgs, _ := s.memRepo.GetRecentMessages(agentID, userID, 20)
	var history []openai.ChatCompletionMessage
	for _, m := range recentMsgs {
		role := openai.ChatMessageRoleUser
		if m.Role == "assistant" {
			role = openai.ChatMessageRoleAssistant
		}
		history = append(history, openai.ChatCompletionMessage{Role: role, Content: m.Content})
	}

	// 添加当前消息
	history = append(history, openai.ChatCompletionMessage{Role: openai.ChatMessageRoleUser, Content: message})

	// 记忆查询工具定义
	tools := []openai.Tool{
		{
			Type: "function",
			Function: &openai.FunctionDefinition{
				Name:        "query_daily_memory",
				Description: "查询某一天的聊天记忆总结。当用户提到过去某天的经历时使用，根据当前时间计算出具体日期。",
				Parameters: json.RawMessage(`{
					"type": "object",
					"properties": {
						"date": {
							"type": "string",
							"description": "要查询的日期，格式为 YYYY-MM-DD"
						}
					},
					"required": ["date"]
				}`),
			},
		},
	}

	// 调用 LLM（可能触发工具调用）
	resp, err := s.llm.ChatWithTools(systemPrompt, history, tools)
	if err != nil {
		return nil, err
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response")
	}

	msg := resp.Choices[0].Message

	// 处理工具调用
	if msg.ToolCalls != nil {
		log.Printf("[tool] model called %d tool(s)", len(msg.ToolCalls))
		// 先把 LLM 调工具的消息（含 tool_calls）加入历史
		history = append(history, msg)

		for _, tc := range msg.ToolCalls {
			log.Printf("[tool] call: %s args=%s", tc.Function.Name, tc.Function.Arguments)
			if tc.Function.Name == "query_daily_memory" {
				var args struct {
					Date string `json:"date"`
				}
				if err := json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil {
					continue
				}
				result, err := s.memSvc.QueryDailyMemory(agentID, userID, args.Date)
				if err != nil {
					result = fmt.Sprintf("查询出错: %v", err)
				}
				// 把工具结果加入对话
				history = append(history, openai.ChatCompletionMessage{
					Role:       openai.ChatMessageRoleTool,
					Content:    result,
					ToolCallID: tc.ID,
				})
			}
		}

		// 用工具结果再次调用 LLM
		resp2, err := s.llm.ChatWithTools(systemPrompt, history, nil)
		if err != nil {
			return nil, err
		}
		if len(resp2.Choices) > 0 {
			msg = resp2.Choices[0].Message
		}
	}

	sessionID := uuid.New().String()

	// 保存消息
	s.memSvc.OnNewMessage(agentID, userID, sessionID, "user", message)
	s.memSvc.OnNewMessage(agentID, userID, sessionID, "assistant", msg.Content)

	return &model.ChatResponse{
		Reply:     msg.Content,
		SessionID: sessionID,
	}, nil
}

// ChatStream 流式对话
func (s *ChatService) ChatStream(agentID, userID, message string, onChunk func(string)) (string, error) {
	agent, err := s.agentRepo.GetByID(agentID)
	if err != nil {
		return "", fmt.Errorf("agent not found: %w", err)
	}

	recentMemory := s.memSvc.GetLatestShortTermMemory(agentID, userID)
	systemPrompt := s.promptB.Build(agent, recentMemory, agent.Name)

	recentMsgs, _ := s.memRepo.GetRecentMessages(agentID, userID, 20)
	var history []openai.ChatCompletionMessage
	for _, m := range recentMsgs {
		role := openai.ChatMessageRoleUser
		if m.Role == "assistant" {
			role = openai.ChatMessageRoleAssistant
		}
		history = append(history, openai.ChatCompletionMessage{Role: role, Content: m.Content})
	}
	history = append(history, openai.ChatCompletionMessage{Role: openai.ChatMessageRoleUser, Content: message})

	fullReply, err := s.llm.ChatStream(systemPrompt, history, onChunk)
	if err != nil {
		return "", err
	}

	sessionID := uuid.New().String()
	s.memSvc.OnNewMessage(agentID, userID, sessionID, "user", message)
	s.memSvc.OnNewMessage(agentID, userID, sessionID, "assistant", fullReply)

	return sessionID, nil
}

// 用于前端流式交互时检查消息计数
func (s *ChatService) GetMessageCount(agentID, userID string) (int, error) {
	return s.memRepo.GetMessageCount(agentID, userID)
}

func (s *ChatService) BuildSystemPromptPreview(agentID string) (string, error) {
	agent, err := s.agentRepo.GetByID(agentID)
	if err != nil {
		return "", err
	}
	return s.promptB.Build(agent, "这里会动态注入最近一次的短期记忆摘要", agent.Name), nil
}
