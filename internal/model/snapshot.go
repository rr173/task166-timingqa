package model

import "time"

// Snapshot 是芯片设计的一次快照，包含时钟域定义、寄存器/组合节点和边连接。
// 生命周期：parsing -> reviewing -> frozen -> expired。
type Snapshot struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	DesignHash  string    `json:"design_hash"`  // 设计内容哈希，用于约束包回溯
	Status      string    `json:"status"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	FrozenAt    *time.Time `json:"frozen_at,omitempty"`
	ExpiredAt   *time.Time `json:"expired_at,omitempty"`
	Version     int       `json:"version"` // 快照版本，每次冻结递增
}

// ClockDomain 定义一个时钟域。
type ClockDomain struct {
	ID         string  `json:"id"`
	SnapshotID string  `json:"snapshot_id"`
	Name       string  `json:"name"`        // 例如 clk_a / clk_b
	Frequency  float64 `json:"frequency"`   // MHz
	Phase      float64 `json:"phase"`       // 相位偏移 ns
	Kind       string  `json:"kind"`        // primary / derived
	ParentID   string  `json:"parent_id,omitempty"` // 派生时钟的父时钟
}

// GraphNode 是连接图中的一个节点：端口、寄存器或组合逻辑。
type GraphNode struct {
	ID         string `json:"id"`
	SnapshotID string `json:"snapshot_id"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`       // port / reg / comb
	ClockID    string `json:"clock_id,omitempty"` // 寄存器所属时钟域
	Critical   bool   `json:"critical"`   // 是否为关键路径节点（数据通路）
	Metadata   string `json:"metadata,omitempty"`
}

// Edge 是节点之间的定向连接。
type Edge struct {
	ID         string `json:"id"`
	SnapshotID string `json:"snapshot_id"`
	FromID     string `json:"from_id"`
	ToID       string `json:"to_id"`
	DelayPS    int64  `json:"delay_ps"` // 边延迟，皮秒
	IsClock    bool   `json:"is_clock"` // 是否时钟边（非数据边）
}

// SnapshotDetail 是快照 + 拓扑聚合视图，供审查页面展示。
type SnapshotDetail struct {
	Snapshot   Snapshot       `json:"snapshot"`
	Clocks     []ClockDomain  `json:"clocks"`
	Nodes      []GraphNode    `json:"nodes"`
	Edges      []Edge         `json:"edges"`
	RuleCount  int            `json:"rule_count"`
	PathCount  int            `json:"path_count"`
}
