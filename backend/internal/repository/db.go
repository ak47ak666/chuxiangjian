package repository

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB(dbPath string) error {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}

	var err error
	DB, err = sql.Open("sqlite", dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}

	DB.SetMaxOpenConns(1) // SQLite 不支持并发写

	if err := createTables(); err != nil {
		return fmt.Errorf("create tables: %w", err)
	}

	log.Println("database initialized:", dbPath)
	return nil
}

func createTables() error {
	tables := []string{
		`CREATE TABLE IF NOT EXISTS agents (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL DEFAULT '',
			basic_info TEXT NOT NULL DEFAULT '{}',
			personality TEXT NOT NULL DEFAULT '{}',
			values_data TEXT NOT NULL DEFAULT '{}',
			chat_style TEXT NOT NULL DEFAULT '{}',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS short_term_memories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			agent_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			summary TEXT NOT NULL,
			msg_start INTEGER NOT NULL DEFAULT 0,
			msg_end INTEGER NOT NULL DEFAULT 0,
			msg_count INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS daily_memories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			agent_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			date TEXT NOT NULL,
			summary TEXT NOT NULL,
			mem_ids TEXT NOT NULL DEFAULT '[]',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(agent_id, user_id, date)
		)`,
		`CREATE TABLE IF NOT EXISTS messages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			agent_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			session_id TEXT NOT NULL,
			role TEXT NOT NULL CHECK(role IN ('user','assistant')),
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS agent_backfill (
			agent_id TEXT PRIMARY KEY,
			last_backfill_date TEXT NOT NULL DEFAULT '',
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_messages_agent_user 
		 ON messages(agent_id, user_id, created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_short_mem_agent_user 
		 ON short_term_memories(agent_id, user_id, created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_daily_mem_agent_user_date 
		 ON daily_memories(agent_id, user_id, date)`,
		`CREATE TABLE IF NOT EXISTS wechat_connection (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			bot_token TEXT NOT NULL DEFAULT '',
			ilink_bot_id TEXT NOT NULL DEFAULT '',
			ilink_user_id TEXT NOT NULL DEFAULT '',
			baseurl TEXT NOT NULL DEFAULT 'https://ilinkai.weixin.qq.com',
			get_updates_buf TEXT NOT NULL DEFAULT '',
			active_agent_id TEXT NOT NULL DEFAULT '',
			last_backfill_date TEXT NOT NULL DEFAULT '',
			connected INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
	}

	for _, ddl := range tables {
		if _, err := DB.Exec(ddl); err != nil {
			return err
		}
	}

	// 迁移：旧表没有的列，尝试添加（忽略已存在错误）
	DB.Exec(`ALTER TABLE wechat_connection ADD COLUMN active_agent_id TEXT NOT NULL DEFAULT ''`)
	DB.Exec(`ALTER TABLE wechat_connection ADD COLUMN last_backfill_date TEXT NOT NULL DEFAULT ''`)

	return nil
}

func CloseDB() {
	if DB != nil {
		DB.Close()
	}
}
