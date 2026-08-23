// Package review 管理例外规则的版本化审查决定。
package review

import (
	"time"

	"task166-timingqa/internal/model"
)

// Service 处理规则审查决定，保证版本冲突不被后提交覆盖。
type Service struct {
	decisions decisionStore
	rules     ruleStore
	now       func() time.Time
}

type decisionStore interface {
	CreateDecision(d *model.Decision) error
	ListDecisionsByRule(ruleID string) ([]model.Decision, error)
	LatestDecision(ruleID string) (*model.Decision, error)
}

type ruleStore interface {
	GetRule(id string) (*model.Rule, error)
	UpdateRuleStatus(id, status string) error
}

// New 构建审查服务。
func New(d decisionStore, r ruleStore) *Service {
	return &Service{decisions: d, rules: r, now: func() time.Time { return time.Now().UTC() }}
}

// Submit 提交一次审查决定。
// expectedVersion 为客户端携带的规则版本；若与服务端当前版本不一致，
// 说明并发审查已发生，返回 *model.ConflictError（errors.Is 为 ErrConflict），
// 后提交的陈旧审查不得覆盖前一决定，且冲突上下文（已有最新决定）随错误返回。
func (s *Service) Submit(ruleID string, expectedVersion int, decision model.Decision) (*model.Decision, error) {
	rule, err := s.rules.GetRule(ruleID)
	if err != nil {
		return nil, err
	}
	if rule.Status == model.RuleRevoked {
		return nil, model.ErrInvalidState
	}
	if expectedVersion != rule.Version {
		// 版本不一致：另一位审查者已基于更新版本提交决定。
		// 查询已有最新决定，连同版本差异作为冲突上下文返回；不写入任何决定、不推进状态。
		latest, lerr := s.decisions.LatestDecision(ruleID)
		if lerr != nil {
			return nil, lerr
		}
		return nil, &model.ConflictError{Detail: model.ConflictDetail{
			RuleID:          ruleID,
			ExpectedVersion: expectedVersion,
			CurrentVersion:  rule.Version,
			Latest:          latest,
		}}
	}
	// 校验决定状态
	switch decision.Status {
	case model.DecisionApproved, model.DecisionRework:
		// 合法
	case model.DecisionPending:
		return nil, model.ErrInvalidInput
	default:
		return nil, model.ErrInvalidInput
	}
	decision.ID = model.NewID()
	decision.RuleID = ruleID
	decision.RuleVer = rule.Version
	decision.CreatedAt = s.now()
	if err := s.decisions.CreateDecision(&decision); err != nil {
		return nil, err
	}
	// 依据决定推进规则状态
	switch decision.Status {
	case model.DecisionApproved:
		if err := s.rules.UpdateRuleStatus(ruleID, model.RuleAccepted); err != nil {
			return nil, err
		}
	case model.DecisionRework:
		if err := s.rules.UpdateRuleStatus(ruleID, model.RuleDraft); err != nil {
			return nil, err
		}
	}
	return &decision, nil
}

// History 返回规则的审查历史。
func (s *Service) History(ruleID string) ([]model.Decision, error) {
	return s.decisions.ListDecisionsByRule(ruleID)
}

// Latest 返回规则最新决定。
func (s *Service) Latest(ruleID string) (*model.Decision, error) {
	return s.decisions.LatestDecision(ruleID)
}

// Revoke 撤销一条规则（仅允许已接受或待审状态）。
func (s *Service) Revoke(ruleID string) error {
	rule, err := s.rules.GetRule(ruleID)
	if err != nil {
		return err
	}
	switch rule.Status {
	case model.RuleAccepted, model.RulePending:
		return s.rules.UpdateRuleStatus(ruleID, model.RuleRevoked)
	default:
		return model.ErrInvalidState
	}
}
