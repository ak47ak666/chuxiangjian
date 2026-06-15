package repository

import (
	"ai-chat-agent/internal/model"
	"encoding/json"
	"fmt"
	"time"
)

type MemoryRepo struct{}

func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{}
}

// CreateShortTerm 创建短期记忆
func (r *MemoryRepo) CreateShortTerm(agentID, userID, summary string, msgStart, msgEnd int64, msgCount int) (*model.ShortTermMemory, error) {
	_, err := DB.Exec(
		`INSERT INTO short_term_memories (agent_id, user_id, summary, msg_start, msg_end, msg_count, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		agentID, userID, summary, msgStart, msgEnd, msgCount, time.Now(),
	)
	if err != nil {
		return nil, fmt.Errorf("create short term memory: %w", err)
	}

	// 返回刚插入的记录
	row := DB.QueryRow(`SELECT id, agent_id, user_id, summary, msg_start, msg_end, msg_count, created_at 
		FROM short_term_memories WHERE id = last_insert_rowid()`)
	var m model.ShortTermMemory
	err = row.Scan(&m.ID, &m.AgentID, &m.UserID, &m.Summary, &m.MsgStart, &m.MsgEnd, &m.MsgCount, &m.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// GetLatestShortTerm 获取最近一条短期记忆
func (r *MemoryRepo) GetLatestShortTerm(agentID, userID string) (*model.ShortTermMemory, error) {
	row := DB.QueryRow(
		`SELECT id, agent_id, user_id, summary, msg_start, msg_end, msg_count, created_at
		 FROM short_term_memories WHERE agent_id=? AND user_id=? ORDER BY id DESC LIMIT 1`,
		agentID, userID,
	)
	var m model.ShortTermMemory
	err := row.Scan(&m.ID, &m.AgentID, &m.UserID, &m.Summary, &m.MsgStart, &m.MsgEnd, &m.MsgCount, &m.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// GetTodayShortTermCount 获取今天已生成的短期记忆数量
func (r *MemoryRepo) GetTodayShortTermCount(agentID, userID, date string) (int, error) {
	var count int
	err := DB.QueryRow(
		`SELECT COUNT(*) FROM short_term_memories 
		 WHERE agent_id=? AND user_id=? AND date(created_at)=?`,
		agentID, userID, date,
	).Scan(&count)
	return count, err
}

// GetTodayShortTerms 获取今天的短期记忆列表
func (r *MemoryRepo) GetTodayShortTerms(agentID, userID, date string) ([]*model.ShortTermMemory, error) {
	rows, err := DB.Query(
		`SELECT id, agent_id, user_id, summary, msg_start, msg_end, msg_count, created_at
		 FROM short_term_memories WHERE agent_id=? AND user_id=? AND date(created_at)=?
		 ORDER BY id ASC`,
		agentID, userID, date,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*model.ShortTermMemory
	for rows.Next() {
		var m model.ShortTermMemory
		if err := rows.Scan(&m.ID, &m.AgentID, &m.UserID, &m.Summary, &m.MsgStart, &m.MsgEnd, &m.MsgCount, &m.CreatedAt); err != nil {
			continue
		}
		list = append(list, &m)
	}
	return list, nil
}

// CreateDailyMemory 创建日记忆
func (r *MemoryRepo) CreateDailyMemory(agentID, userID, date, summary string, memIDs []int64) (*model.DailyMemory, error) {
	memIDsJSON, _ := json.Marshal(memIDs)
	_, err := DB.Exec(
		`INSERT INTO daily_memories (agent_id, user_id, date, summary, mem_ids, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT(agent_id, user_id, date) DO UPDATE SET summary=excluded.summary, mem_ids=excluded.mem_ids, created_at=excluded.created_at`,
		agentID, userID, date, summary, string(memIDsJSON), time.Now(),
	)
	if err != nil {
		return nil, fmt.Errorf("create daily memory: %w", err)
	}

	return r.GetDailyMemory(agentID, userID, date)
}

// GetDailyMemory 获取某天的日记忆
func (r *MemoryRepo) GetDailyMemory(agentID, userID, date string) (*model.DailyMemory, error) {
	row := DB.QueryRow(
		`SELECT id, agent_id, user_id, date, summary, mem_ids, created_at
		 FROM daily_memories WHERE agent_id=? AND user_id=? AND date=?`,
		agentID, userID, date,
	)
	var m model.DailyMemory
	var memIDsStr string
	err := row.Scan(&m.ID, &m.AgentID, &m.UserID, &m.Date, &m.Summary, &memIDsStr, &m.CreatedAt)
	if err != nil {
		return nil, err
	}
	json.Unmarshal([]byte(memIDsStr), &m.MemIDs)
	return &m, nil
}

// ListDailyMemories 列出日记忆（分页）
func (r *MemoryRepo) ListDailyMemories(agentID, userID string, page, pageSize int) ([]*model.DailyMemory, int, error) {
	// 总数
	var total int
	DB.QueryRow(`SELECT COUNT(*) FROM daily_memories WHERE agent_id=? AND user_id=?`, agentID, userID).Scan(&total)

	offset := (page - 1) * pageSize
	rows, err := DB.Query(
		`SELECT id, agent_id, user_id, date, summary, mem_ids, created_at
		 FROM daily_memories WHERE agent_id=? AND user_id=?
		 ORDER BY date DESC LIMIT ? OFFSET ?`,
		agentID, userID, pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*model.DailyMemory
	for rows.Next() {
		var m model.DailyMemory
		var memIDsStr string
		if err := rows.Scan(&m.ID, &m.AgentID, &m.UserID, &m.Date, &m.Summary, &memIDsStr, &m.CreatedAt); err != nil {
			continue
		}
		json.Unmarshal([]byte(memIDsStr), &m.MemIDs)
		list = append(list, &m)
	}
	return list, total, nil
}

// SaveMessage 保存聊天消息
func (r *MemoryRepo) SaveMessage(agentID, userID, sessionID, role, content string) (int64, error) {
	result, err := DB.Exec(
		`INSERT INTO messages (agent_id, user_id, session_id, role, content, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		agentID, userID, sessionID, role, content, time.Now(),
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// GetMessageCount 获取用户和 Agent 的总消息数
func (r *MemoryRepo) GetMessageCount(agentID, userID string) (int, error) {
	var count int
	err := DB.QueryRow(
		`SELECT COUNT(*) FROM messages WHERE agent_id=? AND user_id=?`,
		agentID, userID,
	).Scan(&count)
	return count, err
}

// GetRecentMessages 获取最近的 N 条消息
func (r *MemoryRepo) GetRecentMessages(agentID, userID string, limit int) ([]*model.ChatMessage, error) {
	rows, err := DB.Query(
		`SELECT id, agent_id, user_id, session_id, role, content, created_at
		 FROM messages WHERE agent_id=? AND user_id=?
		 ORDER BY id DESC LIMIT ?`,
		agentID, userID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []*model.ChatMessage
	for rows.Next() {
		var m model.ChatMessage
		if err := rows.Scan(&m.ID, &m.AgentID, &m.UserID, &m.SessionID, &m.Role, &m.Content, &m.CreatedAt); err != nil {
			continue
		}
		msgs = append(msgs, &m)
	}
	// 反转成时间正序
	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
	return msgs, nil
}

// GetMessagesByDate 获取某天的所有消息（按时间正序）
func (r *MemoryRepo) GetMessagesByDate(agentID, userID, date string) ([]*model.ChatMessage, error) {
	rows, err := DB.Query(
		`SELECT id, agent_id, user_id, session_id, role, content, created_at
		 FROM messages WHERE agent_id=? AND user_id=? AND date(created_at)=?
		 ORDER BY id ASC`,
		agentID, userID, date,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []*model.ChatMessage
	for rows.Next() {
		var m model.ChatMessage
		if err := rows.Scan(&m.ID, &m.AgentID, &m.UserID, &m.SessionID, &m.Role, &m.Content, &m.CreatedAt); err != nil {
			continue
		}
		msgs = append(msgs, &m)
	}
	return msgs, nil
}

// HasMessagesOnDate 检查某天是否有聊天记录
func (r *MemoryRepo) HasMessagesOnDate(agentID, userID, date string) (bool, error) {
	var count int
	err := DB.QueryRow(
		`SELECT COUNT(*) FROM messages WHERE agent_id=? AND user_id=? AND date(created_at)=?`,
		agentID, userID, date,
	).Scan(&count)
	return count > 0, err
}

// ListMessages 列出聊天消息（分页）
func (r *MemoryRepo) ListMessages(agentID, userID string, page, pageSize int) ([]*model.ChatMessage, int, error) {
	var total int
	DB.QueryRow(`SELECT COUNT(*) FROM messages WHERE agent_id=? AND user_id=?`, agentID, userID).Scan(&total)

	offset := (page - 1) * pageSize
	rows, err := DB.Query(
		`SELECT id, agent_id, user_id, session_id, role, content, created_at
		 FROM messages WHERE agent_id=? AND user_id=?
		 ORDER BY id DESC LIMIT ? OFFSET ?`,
		agentID, userID, pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*model.ChatMessage
	for rows.Next() {
		var m model.ChatMessage
		if err := rows.Scan(&m.ID, &m.AgentID, &m.UserID, &m.SessionID, &m.Role, &m.Content, &m.CreatedAt); err != nil {
			continue
		}
		list = append(list, &m)
	}
	return list, total, nil
}
