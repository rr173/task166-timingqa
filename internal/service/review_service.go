package service

import (
	"time"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/review"
)

// ReviewService 封装版本化审查逻辑。
type ReviewService struct {
	review *review.Service
	repo   ReviewRepo
	now    func() time.Time
}

// NewReviewService 构建审查服务。
func NewReviewService(r ReviewRepo, ruleRepo RuleRepo) *ReviewService {
	svc := review.New(r, ruleRepo)
	return &ReviewService{review: svc, repo: r, now: func() time.Time { return time.Now().UTC() }}
}

// Submit 提交审查决定；版本冲突返回 ErrConflict。
func (s *ReviewService) Submit(ruleID string, expectedVersion int, status, reviewer, comment string) (*model.Decision, error) {
	if reviewer == "" {
		return nil, model.ErrInvalidInput
	}
	d := model.Decision{Status: status, Reviewer: reviewer, Comment: comment}
	return s.review.Submit(ruleID, expectedVersion, d)
}

// History 返回审查历史。
func (s *ReviewService) History(ruleID string) ([]model.Decision, error) {
	return s.review.History(ruleID)
}

// Latest 返回最新决定。
func (s *ReviewService) Latest(ruleID string) (*model.Decision, error) {
	return s.review.Latest(ruleID)
}

// Revoke 撤销规则。
func (s *ReviewService) Revoke(ruleID string) error {
	return s.review.Revoke(ruleID)
}
