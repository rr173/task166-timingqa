package model

import "time"

// Bundle 是不可变的约束包：冻结一组已接受规则，绑定设计哈希。
// 生命周期：building -> issued -> superseded。
type Bundle struct {
	ID          string    `json:"id"`
	SnapshotID  string    `json:"snapshot_id"`
	Name        string    `json:"name"`
	DesignHash  string    `json:"design_hash"`
	RuleIDs     []string  `json:"rule_ids"`     // 已接受规则 ID 快照
	Status      string    `json:"status"`
	IssuedAt    *time.Time `json:"issued_at,omitempty"`
	SupersededBy string   `json:"superseded_by,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// BundleIssue 是签发请求。
type BundleIssue struct {
	SnapshotID string   `json:"snapshot_id"`
	Name       string   `json:"name"`
	RuleIDs    []string `json:"rule_ids"`
}

// Stats 是工作台全局统计。
type Stats struct {
	Snapshots      int `json:"snapshots"`
	Rules          int `json:"rules"`
	AcceptedRules  int `json:"accepted_rules"`
	Paths          int `json:"paths"`
	RiskMasked     int `json:"risk_masked"`
	Bundles        int `json:"bundles"`
	IssuedBundles  int `json:"issued_bundles"`
	PendingReviews int `json:"pending_reviews"`
}
