package service

import (
	"time"

	"task166-timingqa/internal/bundle"
	"task166-timingqa/internal/model"
)

// BundleService 封装约束包签发逻辑。
type BundleService struct {
	bundle *bundle.Service
	repo   BundleRepo
	now    func() time.Time
}

// NewBundleService 构建约束包服务。
func NewBundleService(b BundleRepo, s SnapshotRepo, r RuleRepo) *BundleService {
	svc := bundle.New(b, s, r)
	return &BundleService{bundle: svc, repo: b, now: func() time.Time { return time.Now().UTC() }}
}

// Issue 签发约束包。
func (s *BundleService) Issue(req model.BundleIssue) (*model.Bundle, error) {
	return s.bundle.Issue(req)
}

// Replace 以新包替代旧包。
func (s *BundleService) Replace(oldID string, req model.BundleIssue) (*model.Bundle, error) {
	if len(req.RuleIDs) == 0 {
		req.RuleIDs = nil
	}
	return s.bundle.Replace(oldID, req)
}

// Get 取约束包。
func (s *BundleService) Get(id string) (*model.Bundle, error) {
	return s.bundle.GetBundle(id)
}

// List 列约束包。
func (s *BundleService) List() ([]model.Bundle, error) {
	return s.bundle.ListBundles()
}
