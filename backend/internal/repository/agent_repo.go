package repository

import (
	"ai-chat-agent/internal/model"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type AgentRepo struct{}

func NewAgentRepo() *AgentRepo {
	return &AgentRepo{}
}

func (r *AgentRepo) Create(req model.CreateAgentRequest) (*model.Agent, error) {
	id := uuid.New().String()
	now := time.Now()

	basicJSON, _ := json.Marshal(req.BasicInfo)
	personalityJSON, _ := json.Marshal(req.Personality)
	values_dataJSON, _ := json.Marshal(req.Values)
	chatStyleJSON, _ := json.Marshal(req.ChatStyle)

	_, err := DB.Exec(
		`INSERT INTO agents (id, name, basic_info, personality, values_data, chat_style, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, req.Name, string(basicJSON), string(personalityJSON),
		string(values_dataJSON), string(chatStyleJSON), now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("insert agent: %w", err)
	}

	return r.GetByID(id)
}

func (r *AgentRepo) Update(id string, req model.UpdateAgentRequest) (*model.Agent, error) {
	now := time.Now()

	if req.Name != nil {
		DB.Exec(`UPDATE agents SET name=?, updated_at=? WHERE id=?`, *req.Name, now, id)
	}
	if req.BasicInfo != nil {
		b, _ := json.Marshal(req.BasicInfo)
		DB.Exec(`UPDATE agents SET basic_info=?, updated_at=? WHERE id=?`, string(b), now, id)
	}
	if req.Personality != nil {
		b, _ := json.Marshal(req.Personality)
		DB.Exec(`UPDATE agents SET personality=?, updated_at=? WHERE id=?`, string(b), now, id)
	}
	if req.Values != nil {
		b, _ := json.Marshal(req.Values)
		DB.Exec(`UPDATE agents SET values_data=?, updated_at=? WHERE id=?`, string(b), now, id)
	}
	if req.ChatStyle != nil {
		b, _ := json.Marshal(req.ChatStyle)
		DB.Exec(`UPDATE agents SET chat_style=?, updated_at=? WHERE id=?`, string(b), now, id)
	}

	return r.GetByID(id)
}

func (r *AgentRepo) Delete(id string) error {
	_, err := DB.Exec(`DELETE FROM agents WHERE id=?`, id)
	return err
}

func (r *AgentRepo) GetByID(id string) (*model.Agent, error) {
	row := DB.QueryRow(`SELECT id, name, basic_info, personality, values_data, chat_style, created_at, updated_at FROM agents WHERE id=?`, id)

	var agent model.Agent
	var basicJSON, personalityJSON, values_dataJSON, chatStyleJSON string

	err := row.Scan(
		&agent.ID, &agent.Name,
		&basicJSON, &personalityJSON, &values_dataJSON, &chatStyleJSON,
		&agent.CreatedAt, &agent.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("agent not found: %w", err)
	}

	json.Unmarshal([]byte(basicJSON), &agent.BasicInfo)
	json.Unmarshal([]byte(personalityJSON), &agent.Personality)
	json.Unmarshal([]byte(values_dataJSON), &agent.Values)
	json.Unmarshal([]byte(chatStyleJSON), &agent.ChatStyle)

	return &agent, nil
}

func (r *AgentRepo) List() ([]*model.Agent, error) {
	rows, err := DB.Query(`SELECT id, name, basic_info, personality, values_data, chat_style, created_at, updated_at FROM agents ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var agents []*model.Agent
	for rows.Next() {
		var agent model.Agent
		var basicJSON, personalityJSON, values_dataJSON, chatStyleJSON string
		if err := rows.Scan(
			&agent.ID, &agent.Name,
			&basicJSON, &personalityJSON, &values_dataJSON, &chatStyleJSON,
			&agent.CreatedAt, &agent.UpdatedAt,
		); err != nil {
			continue
		}
		json.Unmarshal([]byte(basicJSON), &agent.BasicInfo)
		json.Unmarshal([]byte(personalityJSON), &agent.Personality)
		json.Unmarshal([]byte(values_dataJSON), &agent.Values)
		json.Unmarshal([]byte(chatStyleJSON), &agent.ChatStyle)
		agents = append(agents, &agent)
	}
	return agents, nil
}
