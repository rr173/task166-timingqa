package model

import "time"

// Rule 是一条时序例外规则，例如 false_path / multicycle。
// 生命周期：draft -> pending -> accepted|rejected，或从 pending 撤销 revoked。
type Rule struct {
	ID         string    `json:"id"`
	SnapshotID string    `json:"snapshot_id"`
	Type       string    `json:"type"`                   // false_path / multicycle / max_delay
	FromRef    string    `json:"from_ref"`               // 起点引用：节点名或时钟域名
	ToRef      string    `json:"to_ref"`                 // 终点引用：节点名或时钟域名
	ClockRef   string    `json:"clock_ref"`              // 限制到某个时钟域（可选）
	Cycles     int       `json:"cycles"`                 // multicycle 周期数
	MaxDelayPS int64     `json:"max_delay_ps,omitempty"` // max_delay 上限
	Reason     string    `json:"reason"`                 // 提交理由，审查依据
	Text       string    `json:"text"`                   // 原始规则文本，用于重复检测
	Hash       string    `json:"hash"`                   // 规则文本哈希
	Status     string    `json:"status"`
	Version    int       `json:"version"` // 规则版本，审查冲突比较基准
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Decision 是一次审查决定，附着在规则上，携带版本号。
type Decision struct {
	ID        string    `json:"id"`
	RuleID    string    `json:"rule_id"`
	RuleVer   int       `json:"rule_version"` // 审查所针对的规则版本
	Status    string    `json:"status"`       // pending / approved / rework
	Reviewer  string    `json:"reviewer"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
}

// RuleDetail 是规则 + 影响路径 + 决定的聚合视图。
type RuleDetail struct {
	Rule      Rule       `json:"rule"`
	Covered   []string   `json:"covered_path_ids"`
	Missed    []string   `json:"missed_path_ids"`
	Decisions []Decision `json:"decisions"`
}

// NewRuleHash 计算快照内规则文本的稳定哈希（FNV-1a 64 位）。
// 同一文本在不同设计快照中是不同审查对象，必须参与幂等键计算。
func NewRuleHash(snapshotID, text string) string {
	const offset64 = 14695981039346656037
	const prime64 = 1099511628211
	h := uint64(offset64)
	key := snapshotID + "\x00" + text
	for i := 0; i < len(key); i++ {
		h ^= uint64(key[i])
		h *= prime64
	}
	const hex = "0123456789abcdef"
	buf := make([]byte, 16)
	for i := 0; i < 16; i++ {
		buf[i] = hex[(h>>uint(60-i*4))&0xf]
	}
	return string(buf)
}
