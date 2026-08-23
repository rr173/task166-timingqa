package model

import "time"

// Path 是一条寄存器到寄存器（或端口到寄存器）的时序路径。
// 生命周期：pending -> proven | risk_mask | invalid。
type Path struct {
	ID          string    `json:"id"`
	SnapshotID  string    `json:"snapshot_id"`
	FromNodeID  string    `json:"from_node_id"`
	FromClockID string    `json:"from_clock_id"`
	ToNodeID    string    `json:"to_node_id"`
	ToClockID   string    `json:"to_clock_id"`
	CrossClock  bool      `json:"cross_clock"`  // 是否跨时钟域
	Critical    bool      `json:"critical"`     // 是否关键路径
	DelayPS     int64     `json:"delay_ps"`     // 路径总延迟
	HopCount    int       `json:"hop_count"`    // 边数
	Status      string    `json:"status"`       // pending/proven/risk_mask/invalid
	CoveredBy   []string  `json:"covered_by"`   // 覆盖此路径的规则 ID
	Nodes       []string  `json:"nodes"`        // 途经节点（含起终点）
	Proof       string    `json:"proof"`        // 覆盖证明摘要
	CreatedAt   time.Time `json:"created_at"`
}

// Cursor 是路径枚举游标：服务重启后从未完成位置继续。
type Cursor struct {
	ID          string    `json:"id"`
	SnapshotID  string    `json:"snapshot_id"`
	Position    int       `json:"position"` // 已处理的起点索引
	Total       int       `json:"total"`    // 起点总数
	Done        bool      `json:"done"`     // 是否全部完成
	UpdatedAt   time.Time `json:"updated_at"`
}

// Proof 是单条路径的覆盖证据，供审查者逐条核对。
type Proof struct {
	PathID      string   `json:"path_id"`
	PathSummary string   `json:"path_summary"`
	Covered     bool     `json:"covered"`     // 是否被任一规则覆盖
	ByRules     []string `json:"by_rules"`    // 覆盖规则
	RiskMasked  bool     `json:"risk_masked"` // 是否风险遮蔽（规则同时覆盖关键路径）
	MissedRules []string `json:"missed_rules"` // 应覆盖但未覆盖的规则
	Note        string   `json:"note"`
}

// ProofBundle 是一次规则集对全量路径的证明结果。
type ProofBundle struct {
	SnapshotID  string  `json:"snapshot_id"`
	TotalPaths  int     `json:"total_paths"`
	Covered     int     `json:"covered"`
	RiskMasked  int     `json:"risk_masked"`
	Invalid     int     `json:"invalid"`
	Proofs      []Proof `json:"proofs"`
	GeneratedAt time.Time `json:"generated_at"`
}
