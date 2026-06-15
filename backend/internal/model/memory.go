package model

import "time"

// ShortTermMemory 短期记忆（每 N 条消息总结一次）
type ShortTermMemory struct {
	ID        int64     `json:"id"`
	AgentID   string    `json:"agent_id"`
	UserID    string    `json:"user_id"`     // 用户标识
	Summary   string    `json:"summary"`
	MsgStart  int64     `json:"msg_start"`
	MsgEnd    int64     `json:"msg_end"`
	MsgCount  int       `json:"msg_count"`
	CreatedAt time.Time `json:"created_at"`
}

// DailyMemory 日记忆（每天一条）
type DailyMemory struct {
	ID        int64     `json:"id"`
	AgentID   string    `json:"agent_id"`
	UserID    string    `json:"user_id"`
	Date      string    `json:"date"` // 格式: 2026-06-14
	Summary   string    `json:"summary"`
	MemIDs    []int64   `json:"mem_ids"` // 关联的短期记忆 ID 列表
	CreatedAt time.Time `json:"created_at"`
}

// ChatMessage 聊天消息
type ChatMessage struct {
	ID        int64     `json:"id"`
	AgentID   string    `json:"agent_id"`
	UserID    string    `json:"user_id"`
	SessionID string    `json:"session_id"`
	Role      string    `json:"role"` // user / assistant
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// ChatRequest 聊天请求
type ChatRequest struct {
	AgentID string `json:"agent_id" binding:"required"`
	Message string `json:"message" binding:"required"`
	Stream  bool   `json:"stream"`
}

// ChatResponse 聊天响应
type ChatResponse struct {
	Reply     string `json:"reply"`
	SessionID string `json:"session_id"`
}

// MemoryQueryRequest 记忆查询请求（工具调用）
type MemoryQueryRequest struct {
	Date    string `json:"date" binding:"required"` // 2026-06-14
	AgentID string `json:"agent_id" binding:"required"`
	UserID  string `json:"user_id" binding:"required"`
}
