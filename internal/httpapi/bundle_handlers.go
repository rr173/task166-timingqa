package httpapi

import (
	"encoding/json"
	"net/http"

	"task166-timingqa/internal/model"
)

// handleIssueBundle 签发约束包。
func (s *Server) handleIssueBundle(w http.ResponseWriter, r *http.Request) {
	var req model.BundleIssue
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, model.ErrInvalidInput)
		return
	}
	b, err := s.app.Bundle.Issue(req)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

// handleListBundles 列出约束包。
func (s *Server) handleListBundles(w http.ResponseWriter, r *http.Request) {
	bs, err := s.app.Bundle.List()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, bs)
}

// handleGetBundle 取单个约束包。
func (s *Server) handleGetBundle(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	b, err := s.app.Bundle.Get(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

// handleReplaceBundle 以新约束包替代旧包。
func (s *Server) handleReplaceBundle(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	var req model.BundleIssue
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, model.ErrInvalidInput)
		return
	}
	if len(req.RuleIDs) == 0 {
		req.RuleIDs = nil
	}
	b, err := s.app.Bundle.Replace(id, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}
