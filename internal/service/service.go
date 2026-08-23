// Package service 编排核心业务流程：快照管理、路径分析、规则审查与约束包签发。
package service

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/parser"
)

// App 聚合所有依赖，是 HTTP 层与 smoke-test 的唯一入口。
type App struct {
	Store    Store
	Snapshot *SnapshotService
	Path     *PathService
	Rule     *RuleService
	Review   *ReviewService
	Bundle   *BundleService
}

// Store 是 service 层所需存储接口的聚合。
type Store interface {
	SnapshotRepo
	GraphRepo
	RuleRepo
	PathRepo
	ReviewRepo
	BundleRepo
	CursorRepo
}

// 各仓储接口（由 store.Store 实现）。
type SnapshotRepo interface {
	CreateSnapshot(sn *model.Snapshot) error
	GetSnapshot(id string) (*model.Snapshot, error)
	ListSnapshots() ([]model.Snapshot, error)
	UpdateSnapshotStatus(id, status string) error
	CountSnapshots() (int, error)
}

type GraphRepo interface {
	CreateClock(c *model.ClockDomain) error
	ListClocks(snapshotID string) ([]model.ClockDomain, error)
	GetClockByName(snapshotID, name string) (*model.ClockDomain, error)
	CreateNode(n *model.GraphNode) error
	GetNodeByName(snapshotID, name string) (*model.GraphNode, error)
	GetNode(id string) (*model.GraphNode, error)
	ListNodes(snapshotID string) ([]model.GraphNode, error)
	CreateEdge(e *model.Edge) error
	ListEdges(snapshotID string) ([]model.Edge, error)
	CountNodes(snapshotID string) (int, error)
	CountEdges(snapshotID string) (int, error)
}

type RuleRepo interface {
	CreateRule(r *model.Rule) error
	GetRuleByHash(snapshotID, hash string) (*model.Rule, error)
	GetRule(id string) (*model.Rule, error)
	ListRules(snapshotID string) ([]model.Rule, error)
	UpdateRuleStatus(id, status string) error
	ListRulesByIDs(ids []string) ([]model.Rule, error)
	CountRules(snapshotID string) (int, error)
	CountRulesStatus(snapshotID, status string) (int, error)
	CountRulesAll() (int, error)
}

type PathRepo interface {
	CreatePath(p *model.Path) error
	GetPath(id string) (*model.Path, error)
	ListPaths(snapshotID, status string, limit int) ([]model.Path, error)
	UpdatePathStatus(id, status string) error
	UpdatePathProof(id, status string, coveredBy []string, proof string) error
	CountPaths(snapshotID string) (int, error)
	CountPathsStatus(snapshotID, status string) (int, error)
	CountPathsAll() (int, error)
	GetPathsByIDs(ids []string) ([]model.Path, error)
	// 游标（重启恢复）
	UpsertCursor(c *model.Cursor) error
	GetCursor(snapshotID string) (*model.Cursor, error)
}

type ReviewRepo interface {
	CreateDecision(d *model.Decision) error
	ListDecisionsByRule(ruleID string) ([]model.Decision, error)
	LatestDecision(ruleID string) (*model.Decision, error)
	CountPendingReviews() (int, error)
	CountDecisions(ruleID string) (int, error)
}

type BundleRepo interface {
	CreateBundle(b *model.Bundle) error
	GetBundle(id string) (*model.Bundle, error)
	ListBundles() ([]model.Bundle, error)
	UpdateBundleIssued(id string) error
	SupersedeBundle(oldID, newID string) error
	CountBundles() (int, error)
	CountIssuedBundles() (int, error)
}

type CursorRepo interface {
	UpsertCursor(c *model.Cursor) error
	GetCursor(snapshotID string) (*model.Cursor, error)
}

// New 组装应用。
func New(st Store) *App {
	a := &App{Store: st}
	a.Snapshot = NewSnapshotService(st, st)
	a.Path = NewPathService(st, st, st, st)
	a.Rule = NewRuleService(st, st, st, st)
	a.Review = NewReviewService(st, st)
	a.Bundle = NewBundleService(st, st, st)
	return a
}

// Stats 返回工作台全局统计。
func (a *App) Stats() (*model.Stats, error) {
	st := &model.Stats{}
	var err error
	if st.Snapshots, err = a.Store.CountSnapshots(); err != nil {
		return nil, err
	}
	if st.Rules, err = a.Store.CountRulesAll(); err != nil {
		return nil, err
	}
	if st.Paths, err = a.Store.CountPathsAll(); err != nil {
		return nil, err
	}
	if st.RiskMasked, err = a.Store.CountPathsAll(); err != nil {
		return nil, err
	}
	if st.Bundles, err = a.Store.CountBundles(); err != nil {
		return nil, err
	}
	if st.IssuedBundles, err = a.Store.CountIssuedBundles(); err != nil {
		return nil, err
	}
	if st.PendingReviews, err = a.Store.CountPendingReviews(); err != nil {
		return nil, err
	}
	// RiskMasked 用全局风险遮蔽路径数（以 risk_mask 状态计）。
	// Store 接口未暴露按状态全局统计，这里通过各快照聚合。
	if err := a.aggregateRiskMasked(st); err != nil {
		return nil, err
	}
	// AcceptedRules 聚合各快照 accepted 规则数。
	if err := a.aggregateAccepted(st); err != nil {
		return nil, err
	}
	return st, nil
}

func (a *App) aggregateRiskMasked(st *model.Stats) error {
	snaps, err := a.Store.ListSnapshots()
	if err != nil {
		return err
	}
	total := 0
	for _, sn := range snaps {
		n, err := a.Store.CountPathsStatus(sn.ID, model.PathRiskMask)
		if err != nil {
			return err
		}
		total += n
	}
	st.RiskMasked = total
	return nil
}

func (a *App) aggregateAccepted(st *model.Stats) error {
	snaps, err := a.Store.ListSnapshots()
	if err != nil {
		return err
	}
	total := 0
	for _, sn := range snaps {
		n, err := a.Store.CountRulesStatus(sn.ID, model.RuleAccepted)
		if err != nil {
			return err
		}
		total += n
	}
	st.AcceptedRules = total
	return nil
}

// DesignHash 计算设计文本的 SHA-256 摘要。
func DesignHash(text string) string {
	h := sha256.Sum256([]byte(text))
	return hex.EncodeToString(h[:])
}

// LoadDesign 解析设计文本并落库（时钟/节点/边）。
// parser 产出的边引用节点名称，此处解析为节点 ID 后写入。
func (a *App) LoadDesign(snapshotID, text string) (*parser.Design, error) {
	d, err := parser.Parse(text)
	if err != nil {
		return nil, err
	}
	for i := range d.Clocks {
		d.Clocks[i].SnapshotID = snapshotID
		if err := a.Store.CreateClock(&d.Clocks[i]); err != nil {
			return nil, fmt.Errorf("save clock: %w", err)
		}
	}
	nameToID := make(map[string]string, len(d.Nodes))
	for i := range d.Nodes {
		d.Nodes[i].SnapshotID = snapshotID
		if err := a.Store.CreateNode(&d.Nodes[i]); err != nil {
			return nil, fmt.Errorf("save node: %w", err)
		}
		nameToID[d.Nodes[i].Name] = d.Nodes[i].ID
	}
	for i := range d.Edges {
		d.Edges[i].SnapshotID = snapshotID
		fromID, fromOK := nameToID[d.Edges[i].FromID]
		toID, toOK := nameToID[d.Edges[i].ToID]
		if !fromOK || !toOK {
			return nil, fmt.Errorf("边引用未知节点: %s -> %s", d.Edges[i].FromID, d.Edges[i].ToID)
		}
		d.Edges[i].FromID = fromID
		d.Edges[i].ToID = toID
		if err := a.Store.CreateEdge(&d.Edges[i]); err != nil {
			return nil, fmt.Errorf("save edge: %w", err)
		}
	}
	return d, nil
}
