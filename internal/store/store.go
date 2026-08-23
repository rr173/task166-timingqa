// Package store 提供 SQLite 持久化：建表迁移、CRUD、游标恢复。
package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// Store 封装 SQLite 连接与所有仓储操作。
type Store struct {
	db *sql.DB
}

// Open 打开（或创建）SQLite 数据库并执行迁移。
// path 为空时使用内存数据库（仅供测试）。
func Open(path string) (*Store, error) {
	dsn := ":memory:"
	if path != "" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil && filepath.Dir(path) != "." {
			// 目录创建失败不致命，交给 sqlite 报错
		}
		dsn = path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1) // SQLite 单写者，串行化保证事务安全
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close 关闭数据库连接。
func (s *Store) Close() error { return s.db.Close() }

// DB 暴露底层连接（供 service 层做事务编排）。
func (s *Store) DB() *sql.DB { return s.db }

// migrate 执行建表迁移（幂等）。
func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS snapshots (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			design_hash TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			frozen_at TEXT,
			expired_at TEXT,
			version INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS clock_domains (
			id TEXT PRIMARY KEY,
			snapshot_id TEXT NOT NULL,
			name TEXT NOT NULL,
			frequency REAL NOT NULL DEFAULT 0,
			phase REAL NOT NULL DEFAULT 0,
			kind TEXT NOT NULL DEFAULT 'primary',
			parent_id TEXT NOT NULL DEFAULT '',
			UNIQUE(snapshot_id, name)
		)`,
		`CREATE TABLE IF NOT EXISTS graph_nodes (
			id TEXT PRIMARY KEY,
			snapshot_id TEXT NOT NULL,
			name TEXT NOT NULL,
			kind TEXT NOT NULL,
			clock_id TEXT NOT NULL DEFAULT '',
			critical INTEGER NOT NULL DEFAULT 0,
			metadata TEXT NOT NULL DEFAULT '',
			UNIQUE(snapshot_id, name)
		)`,
		`CREATE TABLE IF NOT EXISTS graph_edges (
			id TEXT PRIMARY KEY,
			snapshot_id TEXT NOT NULL,
			from_id TEXT NOT NULL,
			to_id TEXT NOT NULL,
			delay_ps INTEGER NOT NULL DEFAULT 0,
			is_clock INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS rules (
			id TEXT PRIMARY KEY,
			snapshot_id TEXT NOT NULL,
			type TEXT NOT NULL,
			from_ref TEXT NOT NULL,
			to_ref TEXT NOT NULL,
			clock_ref TEXT NOT NULL DEFAULT '',
			cycles INTEGER NOT NULL DEFAULT 0,
			max_delay_ps INTEGER NOT NULL DEFAULT 0,
			reason TEXT NOT NULL DEFAULT '',
			text TEXT NOT NULL,
			hash TEXT NOT NULL,
			status TEXT NOT NULL,
			version INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_rules_snapshot ON rules(snapshot_id)`,
		`CREATE INDEX IF NOT EXISTS idx_rules_hash ON rules(snapshot_id, hash)`,
		`CREATE TABLE IF NOT EXISTS decisions (
			id TEXT PRIMARY KEY,
			rule_id TEXT NOT NULL,
			rule_version INTEGER NOT NULL,
			status TEXT NOT NULL,
			reviewer TEXT NOT NULL DEFAULT '',
			comment TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS paths (
			id TEXT PRIMARY KEY,
			snapshot_id TEXT NOT NULL,
			from_node_id TEXT NOT NULL,
			from_clock_id TEXT NOT NULL DEFAULT '',
			to_node_id TEXT NOT NULL,
			to_clock_id TEXT NOT NULL DEFAULT '',
			cross_clock INTEGER NOT NULL DEFAULT 0,
			critical INTEGER NOT NULL DEFAULT 0,
			delay_ps INTEGER NOT NULL DEFAULT 0,
			hop_count INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending',
			covered_by TEXT NOT NULL DEFAULT '',
			nodes TEXT NOT NULL DEFAULT '',
			proof TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_paths_snapshot ON paths(snapshot_id)`,
		`CREATE TABLE IF NOT EXISTS cursors (
			id TEXT PRIMARY KEY,
			snapshot_id TEXT NOT NULL,
			position INTEGER NOT NULL DEFAULT 0,
			total INTEGER NOT NULL DEFAULT 0,
			done INTEGER NOT NULL DEFAULT 0,
			updated_at TEXT NOT NULL,
			UNIQUE(snapshot_id)
		)`,
		`CREATE TABLE IF NOT EXISTS bundles (
			id TEXT PRIMARY KEY,
			snapshot_id TEXT NOT NULL,
			name TEXT NOT NULL,
			design_hash TEXT NOT NULL DEFAULT '',
			rule_ids TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL,
			issued_at TEXT,
			superseded_by TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		)`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	return nil
}

// now 返回统一时间格式。
func now() string { return time.Now().UTC().Format(time.RFC3339) }

// parseTime 解析 RFC3339 时间，失败返回零值。
func parseTime(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

// joinIDs / splitIDs 在数据库 TEXT 列中序列化 ID 列表。
func joinIDs(ids []string) string { return strings.Join(ids, ",") }

func splitIDs(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}
