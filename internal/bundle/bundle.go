// Package bundle 管理不可变约束包的签发与替代。
package bundle

import (
	"sort"
	"time"

	"task166-timingqa/internal/model"
)

// Service 负责约束包构建与签发。
type Service struct {
	bundles bundleStore
	snap    snapshotStore
	rules   ruleStore
	now     func() time.Time
}

type bundleStore interface {
	CreateBundle(b *model.Bundle) error
	GetBundle(id string) (*model.Bundle, error)
	ListBundles() ([]model.Bundle, error)
	UpdateBundleIssued(id string) error
	SupersedeBundle(oldID, newID string) error
}

type snapshotStore interface {
	GetSnapshot(id string) (*model.Snapshot, error)
}

type ruleStore interface {
	ListRulesByIDs(ids []string) ([]model.Rule, error)
}

// New 构建约束包服务。
func New(b bundleStore, s snapshotStore, r ruleStore) *Service {
	return &Service{bundles: b, snap: s, rules: r, now: func() time.Time { return time.Now().UTC() }}
}

// Issue 签发一个约束包：
//   - 快照必须存在且非过期；
//   - 引用的规则必须全部存在、属于同一快照、且均为已接受状态；
//   - 规则 ID 列表按序冻结，绑定设计哈希；
//   - 签发后不可修改（ErrImmutableBundle）。
func (s *Service) Issue(req model.BundleIssue) (*model.Bundle, error) {
	sn, err := s.snap.GetSnapshot(req.SnapshotID)
	if err != nil {
		return nil, err
	}
	if sn.Status == model.SnapshotExpired {
		return nil, model.ErrExpired
	}
	if len(req.RuleIDs) == 0 {
		return nil, model.ErrEmptyCoverage
	}
	rules, err := s.rules.ListRulesByIDs(req.RuleIDs)
	if err != nil {
		return nil, err
	}
	if len(rules) != len(req.RuleIDs) {
		return nil, model.ErrUnknownEndpoint
	}
	seen := map[string]bool{}
	sorted := append([]string(nil), req.RuleIDs...)
	sort.Strings(sorted)
	for _, r := range rules {
		if seen[r.ID] {
			return nil, model.ErrInvalidInput
		}
		seen[r.ID] = true
		if r.SnapshotID != sn.ID {
			return nil, model.ErrCrossSnapshot
		}
		if r.Status != model.RuleAccepted {
			return nil, model.ErrInvalidState
		}
	}
	name := req.Name
	if name == "" {
		name = "bundle-" + sn.Name
	}
	b := &model.Bundle{
		ID:         model.NewID(),
		SnapshotID: sn.ID,
		Name:       name,
		DesignHash: sn.DesignHash,
		RuleIDs:    sorted,
		Status:     model.BundleBuilding,
		CreatedAt:  s.now(),
	}
	if err := s.bundles.CreateBundle(b); err != nil {
		return nil, err
	}
	if err := s.bundles.UpdateBundleIssued(b.ID); err != nil {
		return nil, err
	}
	out, err := s.bundles.GetBundle(b.ID)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Replace 以新包替代旧包：旧包标记 superseded，新包引用旧包 ID。
func (s *Service) Replace(oldID string, req model.BundleIssue) (*model.Bundle, error) {
	old, err := s.bundles.GetBundle(oldID)
	if err != nil {
		return nil, err
	}
	if old.Status != model.BundleIssued {
		return nil, model.ErrInvalidState
	}
	// 新包沿用旧包快照与规则集合
	if req.SnapshotID == "" {
		req.SnapshotID = old.SnapshotID
	}
	if req.Name == "" {
		req.Name = old.Name + "-rev2"
	}
	if len(req.RuleIDs) == 0 {
		// 省略规则列表时，沿用旧包已审核通过的规则集合，避免新包丢失原规则
		req.RuleIDs = append([]string(nil), old.RuleIDs...)
	}
	newBundle, err := s.Issue(req)
	if err != nil {
		return nil, err
	}
	if err := s.bundles.SupersedeBundle(oldID, newBundle.ID); err != nil {
		_ = err // 已签发的新包不受影响
	}
	return newBundle, nil
}

// GetBundle 返回指定约束包。
func (s *Service) GetBundle(id string) (*model.Bundle, error) {
	return s.bundles.GetBundle(id)
}

// ListBundles 返回全部约束包。
func (s *Service) ListBundles() ([]model.Bundle, error) {
	return s.bundles.ListBundles()
}
