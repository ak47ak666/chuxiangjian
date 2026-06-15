package repository

import (
	"time"
)

// WeChatConnection 微信连接记录
type WeChatConnection struct {
	ID               int64     `json:"id"`
	BotToken         string    `json:"bot_token"`
	ILinkBotID       string    `json:"ilink_bot_id"`
	ILinkUserID      string    `json:"ilink_user_id"`
	BaseURL          string    `json:"baseurl"`
	GetUpdatesBuf    string    `json:"get_updates_buf"`
	ActiveAgentID    string    `json:"active_agent_id"`
	LastBackfillDate string    `json:"last_backfill_date"`
	Connected        bool      `json:"connected"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type WeChatRepo struct{}

func NewWeChatRepo() *WeChatRepo {
	return &WeChatRepo{}
}

// Save 保存/更新微信连接记录
func (r *WeChatRepo) Save(conn *WeChatConnection) error {
	connected := 0
	if conn.Connected {
		connected = 1
	}
	_, err := DB.Exec(`DELETE FROM wechat_connection`)
	if err != nil {
		return err
	}
	_, err = DB.Exec(
		`INSERT INTO wechat_connection (bot_token, ilink_bot_id, ilink_user_id, baseurl, get_updates_buf, active_agent_id, last_backfill_date, connected, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		conn.BotToken, conn.ILinkBotID, conn.ILinkUserID, conn.BaseURL,
		conn.GetUpdatesBuf, conn.ActiveAgentID, conn.LastBackfillDate,
		connected, time.Now(), time.Now(),
	)
	return err
}

// Get 获取最新的连接记录
func (r *WeChatRepo) Get() (*WeChatConnection, error) {
	row := DB.QueryRow(`SELECT id, bot_token, ilink_bot_id, ilink_user_id, baseurl, get_updates_buf, active_agent_id, last_backfill_date, connected, created_at, updated_at
		FROM wechat_connection ORDER BY id DESC LIMIT 1`)

	var conn WeChatConnection
	var connected int
	err := row.Scan(
		&conn.ID, &conn.BotToken, &conn.ILinkBotID, &conn.ILinkUserID,
		&conn.BaseURL, &conn.GetUpdatesBuf, &conn.ActiveAgentID, &conn.LastBackfillDate,
		&connected, &conn.CreatedAt, &conn.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	conn.Connected = connected == 1
	return &conn, nil
}

// UpdateBuf 更新 get_updates_buf 游标
func (r *WeChatRepo) UpdateBuf(buf string) error {
	_, err := DB.Exec(`UPDATE wechat_connection SET get_updates_buf=?, updated_at=?`, buf, time.Now())
	return err
}

// UpdateActiveAgent 更新激活的 Agent ID
func (r *WeChatRepo) UpdateActiveAgent(agentID string) error {
	_, err := DB.Exec(`UPDATE wechat_connection SET active_agent_id=?, updated_at=?`, agentID, time.Now())
	return err
}

// UpdateBackfillDate 更新回补完成日期（全局，兼容旧逻辑）
func (r *WeChatRepo) UpdateBackfillDate(date string) error {
	_, err := DB.Exec(`UPDATE wechat_connection SET last_backfill_date=?, updated_at=?`, date, time.Now())
	return err
}

// GetBackfillDate 获取最后回补日期（全局）
func (r *WeChatRepo) GetBackfillDate() (string, error) {
	var date string
	err := DB.QueryRow(`SELECT last_backfill_date FROM wechat_connection ORDER BY id DESC LIMIT 1`).Scan(&date)
	if err != nil {
		return "", err
	}
	return date, nil
}

// UpdateAgentBackfillDate 更新指定 Agent 的回补完成日期
func (r *WeChatRepo) UpdateAgentBackfillDate(agentID, date string) error {
	_, err := DB.Exec(
		`INSERT INTO agent_backfill (agent_id, last_backfill_date, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(agent_id) DO UPDATE SET last_backfill_date=excluded.last_backfill_date, updated_at=excluded.updated_at`,
		agentID, date, time.Now(),
	)
	return err
}

// GetAgentBackfillDate 获取指定 Agent 的最后回补日期
func (r *WeChatRepo) GetAgentBackfillDate(agentID string) (string, error) {
	var date string
	err := DB.QueryRow(`SELECT last_backfill_date FROM agent_backfill WHERE agent_id=?`, agentID).Scan(&date)
	if err != nil {
		return "", err
	}
	return date, nil
}

// Delete 删除连接记录
func (r *WeChatRepo) Delete() error {
	_, err := DB.Exec(`DELETE FROM wechat_connection`)
	return err
}
