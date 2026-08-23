package httpapi

import (
	"encoding/json"
	"net/http"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/service"
)

// handleSubmitRule 提交例外规则。
func (s *Server) handleSubmitRule(w http.ResponseWriter, r *http.Request) {
	var in service.RuleInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, model.ErrInvalidInput)
		return
	}
	rule, err := s.app.Rule.Submit(in)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rule)
}

// handleListRules 列出快照规则。
func (s *Server) handleListRules(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	rules, err := s.app.Rule.List(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rules)
}

// handleGetRule 取单条规则。
func (s *Server) handleGetRule(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	rule, err := s.app.Rule.Get(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rule)
}

// handlePromoteRule 草稿置为待审。
func (s *Server) handlePromoteRule(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	if err := s.app.Rule.PromoteToPending(id); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": model.RulePending})
}

// handleReviewRule 提交审查决定（带规则版本号，冲突返回 409）。
func (s *Server) handleReviewRule(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	var req struct {
		Version    int    `json:"version"`
		Status     string `json:"status"`
		Reviewer   string `json:"reviewer"`
		Comment    string `json:"comment"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, model.ErrInvalidInput)
		return
	}
	switch req.Status {
	case model.DecisionApproved, model.DecisionRework:
	default:
		writeErr(w, model.ErrInvalidInput)
		return
	}
	d, err := s.app.Review.Submit(id, req.Version, req.Status, req.Reviewer, req.Comment)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

// handleRuleHistory 规则审查历史。
func (s *Server) handleRuleHistory(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	hist, err := s.app.Review.History(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, hist)
}

// handleRevokeRule 撤销规则。
func (s *Server) handleRevokeRule(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	if err := s.app.Review.Revoke(id); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": model.RuleRevoked})
}
