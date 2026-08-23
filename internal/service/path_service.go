package service

import (
	"fmt"
	"time"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/proof"
	"task166-timingqa/internal/timing"
)

// PathService 管理路径枚举、覆盖证明与风险遮蔽分析。
type PathService struct {
	repo  PathRepo
	graph GraphRepo
	snap  SnapshotRepo
	rules RuleRepo
	now   func() time.Time
}

// NewPathService 构建路径服务。
func NewPathService(p PathRepo, g GraphRepo, s SnapshotRepo, r RuleRepo) *PathService {
	return &PathService{repo: p, graph: g, snap: s, rules: r, now: func() time.Time { return time.Now().UTC() }}
}

// Enumerate 执行一轮路径枚举（受游标驱动，支持重启续跑）。
// 返回本批新增路径数与游标状态。
func (s *PathService) Enumerate(snapshotID string, batch int) (*model.Cursor, int, error) {
	if batch <= 0 {
		batch = 50
	}
	sn, err := s.snap.GetSnapshot(snapshotID)
	if err != nil {
		return nil, 0, err
	}
	if sn.Status == model.SnapshotExpired {
		return nil, 0, model.ErrExpired
	}
	cur, err := s.repo.GetCursor(snapshotID)
	if err != nil {
		return nil, 0, err
	}
	if cur == nil {
		cur = &model.Cursor{ID: model.NewID(), SnapshotID: snapshotID}
	}
	if cur.Done {
		return cur, 0, nil
	}
	g, err := s.graphLoad(snapshotID)
	if err != nil {
		return nil, 0, err
	}
	res, err := timing.Enumerate(g, cur.Position, batch, 64)
	if err != nil {
		return nil, 0, err
	}
	// 去重：同快照 + 同起终点 + 同 hop 数视为重复，跳过写入
	existing, err := s.repo.ListPaths(snapshotID, "", 0)
	if err != nil {
		return nil, 0, err
	}
	seen := map[string]bool{}
	for _, p := range existing {
		seen[p.FromNodeID+"|"+p.ToNodeID+"|"+fmt.Sprint(p.HopCount)] = true
	}
	added := 0
	for i := range res.Paths {
		key := res.Paths[i].FromNodeID + "|" + res.Paths[i].ToNodeID + "|" + fmt.Sprint(res.Paths[i].HopCount)
		if seen[key] {
			continue
		}
		seen[key] = true
		if err := s.repo.CreatePath(&res.Paths[i]); err != nil {
			return nil, added, err
		}
		added++
	}
	// 游标前进到本批结束位置，重启后续跑而非从零重枚举。
	cur.Position = res.NextPos
	cur.Total = res.Total
	cur.Done = res.Done
	cur.UpdatedAt = s.now()
	if err := s.repo.UpsertCursor(cur); err != nil {
		return nil, added, err
	}
	return cur, added, nil
}

// Analyze 对快照全量路径执行规则匹配与证明生成，标记风险遮蔽。
func (s *PathService) Analyze(snapshotID string) (*model.ProofBundle, error) {
	sn, err := s.snap.GetSnapshot(snapshotID)
	if err != nil {
		return nil, err
	}
	if sn.Status == model.SnapshotParsing {
		return nil, model.ErrInvalidState
	}
	paths, err := s.repo.ListPaths(snapshotID, "", 0)
	if err != nil {
		return nil, err
	}
	rules, err := s.rules.ListRules(snapshotID)
	if err != nil {
		return nil, err
	}
	g, err := s.graphLoad(snapshotID)
	if err != nil {
		return nil, err
	}
	matcher := timing.NewRuleMatcher(g, rules)
	gen := proof.NewGenerator(g, matcher)
	bundle := gen.ProveAll(paths, proof.CriticalRules(g, rules))
	// 落库路径状态
	for _, pr := range bundle.Proofs {
		status := model.PathProven
		if pr.RiskMasked {
			status = model.PathRiskMask
		}
		if !pr.Covered {
			status = model.PathInvalid
		}
		if err := s.repo.UpdatePathProof(pr.PathID, status, pr.ByRules, pr.Note); err != nil {
			return nil, err
		}
	}
	return &bundle, nil
}

// Proof 返回单条路径的覆盖证明。
func (s *PathService) Proof(pathID string) (*model.Proof, error) {
	p, err := s.repo.GetPath(pathID)
	if err != nil {
		return nil, err
	}
	g, err := s.graphLoad(p.SnapshotID)
	if err != nil {
		return nil, err
	}
	rules, err := s.rules.ListRules(p.SnapshotID)
	if err != nil {
		return nil, err
	}
	matcher := timing.NewRuleMatcher(g, rules)
	gen := proof.NewGenerator(g, matcher)
	pr := gen.ProvePath(p, proof.CriticalRules(g, rules))
	return &pr, nil
}

// List 列出快照路径。
func (s *PathService) List(snapshotID, status string, limit int) ([]model.Path, error) {
	return s.repo.ListPaths(snapshotID, status, limit)
}

// Path 返回单条路径详情。
func (s *PathService) Path(pathID string) (*model.Path, error) {
	return s.repo.GetPath(pathID)
}

// graphLoad 读取快照拓扑并建图。
func (s *PathService) graphLoad(snapshotID string) (*timing.Graph, error) {
	nodes, err := s.graph.ListNodes(snapshotID)
	if err != nil {
		return nil, err
	}
	edges, err := s.graph.ListEdges(snapshotID)
	if err != nil {
		return nil, err
	}
	clocks, err := s.graph.ListClocks(snapshotID)
	if err != nil {
		return nil, err
	}
	g := timing.NewGraph(nodes, edges, clocks)
	g.SnapshotID = snapshotID
	return g, nil
}
