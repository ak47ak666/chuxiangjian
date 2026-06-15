package model

import "time"

// Agent 代表一个 AI 聊天角色的完整配置
type Agent struct {
	ID        string    `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`

	BasicInfo   BasicInfoLayer   `json:"basic_info"`
	Personality PersonalityLayer `json:"personality"`
	Values      ValuesLayer      `json:"values"`
	ChatStyle   ChatStyleLayer   `json:"chat_style"`
}

type BasicInfoLayer struct {
	Name         string `json:"name"`
	Age          int    `json:"age"`
	Gender       string `json:"gender"`
	Occupation   string `json:"occupation"`
	Location     string `json:"location"`
	Relationship string `json:"relationship"`
	Background   string `json:"background"`
}

type PersonalityLayer struct {
	Traits       []string `json:"traits"`
	MBTI         string   `json:"mbti"`
	Hobbies      []string `json:"hobbies"`
}

type ValuesLayer struct {
	Principles   []string `json:"principles"`
	LifeAttitude string   `json:"life_attitude"`
	MoralStand   string   `json:"moral_stand"`
}

type ChatStyleLayer struct {
	Tone        string   `json:"tone"`
	Formality   int      `json:"formality"`   // 1-5
	ResponseLen int      `json:"response_len"` // 1-5
	EmojiFreq   int      `json:"emoji_freq"`   // 1-5
	Language    string   `json:"language"`
	Catchphrases []string `json:"catchphrases"`
}

// CreateAgentRequest 创建 Agent 的请求体
type CreateAgentRequest struct {
	Name        string            `json:"name" binding:"required"`
	BasicInfo   BasicInfoLayer    `json:"basic_info"`
	Personality PersonalityLayer  `json:"personality"`
	Values      ValuesLayer       `json:"values"`
	ChatStyle   ChatStyleLayer    `json:"chat_style"`
}

// UpdateAgentRequest 更新 Agent 的请求体
type UpdateAgentRequest struct {
	Name        *string           `json:"name,omitempty"`
	BasicInfo   *BasicInfoLayer   `json:"basic_info,omitempty"`
	Personality *PersonalityLayer `json:"personality,omitempty"`
	Values      *ValuesLayer      `json:"values,omitempty"`
	ChatStyle   *ChatStyleLayer   `json:"chat_style,omitempty"`
}
