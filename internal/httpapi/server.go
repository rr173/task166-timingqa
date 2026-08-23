// Package httpapi 提供 REST API 路由与处理器。
package httpapi

import (
	_ "embed"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/service"
)

//go:embed web/index.html
var reviewWorkbench []byte

// Server 是 HTTP 服务。
type Server struct {
	app *service.App
	mux *http.ServeMux
}

// New 构建 HTTP 服务并注册路由。
func New(app *service.App) *Server {
	s := &Server{app: app, mux: http.NewServeMux()}
	s.routes()
	return s
}

// Handler 返回标准 http.Handler（供 main 使用）。
func (s *Server) Handler() http.Handler {
	return s.mux
}

// routes 注册全部路由，前缀统一为 /api。
func (s *Server) routes() {
	// 审查工作台是面向工程师的入口；具体业务数据仍通过同源 JSON API 获取。
	s.mux.HandleFunc("GET /", s.handleReviewWorkbench)

	// 健康与统计
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/stats", s.handleStats)

	// 设计快照
	s.mux.HandleFunc("POST /api/snapshots", s.handleCreateSnapshot)
	s.mux.HandleFunc("GET /api/snapshots", s.handleListSnapshots)
	s.mux.HandleFunc("GET /api/snapshots/{id}", s.handleGetSnapshot)
	s.mux.HandleFunc("POST /api/snapshots/{id}/load", s.handleLoadDesign)
	s.mux.HandleFunc("POST /api/snapshots/{id}/reviewable", s.handleMarkReviewable)
	s.mux.HandleFunc("POST /api/snapshots/{id}/freeze", s.handleFreezeSnapshot)
	s.mux.HandleFunc("POST /api/snapshots/{id}/expire", s.handleExpireSnapshot)
	s.mux.HandleFunc("GET /api/snapshots/{id}/clocks", s.handleListClocks)
	s.mux.HandleFunc("POST /api/snapshots/{id}/clocks", s.handleCreateClock)
	s.mux.HandleFunc("GET /api/snapshots/{id}/nodes", s.handleListNodes)
	s.mux.HandleFunc("POST /api/snapshots/{id}/nodes", s.handleCreateNode)
	s.mux.HandleFunc("POST /api/snapshots/{id}/edges", s.handleCreateEdge)
	s.mux.HandleFunc("GET /api/snapshots/{id}/graph", s.handleSnapshotDetail)

	// 路径分析
	s.mux.HandleFunc("POST /api/snapshots/{id}/enumerate", s.handleEnumerate)
	s.mux.HandleFunc("POST /api/snapshots/{id}/analyze", s.handleAnalyze)
	s.mux.HandleFunc("GET /api/snapshots/{id}/paths", s.handleListPaths)
	s.mux.HandleFunc("GET /api/paths/{id}", s.handleGetPath)
	s.mux.HandleFunc("GET /api/paths/{id}/proof", s.handlePathProof)

	// 例外规则
	s.mux.HandleFunc("POST /api/rules", s.handleSubmitRule)
	s.mux.HandleFunc("GET /api/snapshots/{id}/rules", s.handleListRules)
	s.mux.HandleFunc("GET /api/rules/{id}", s.handleGetRule)
	s.mux.HandleFunc("POST /api/rules/{id}/pending", s.handlePromoteRule)

	// 审查决定
	s.mux.HandleFunc("POST /api/rules/{id}/review", s.handleReviewRule)
	s.mux.HandleFunc("GET /api/rules/{id}/reviews", s.handleRuleHistory)
	s.mux.HandleFunc("POST /api/rules/{id}/revoke", s.handleRevokeRule)

	// 约束包
	s.mux.HandleFunc("POST /api/bundles", s.handleIssueBundle)
	s.mux.HandleFunc("GET /api/bundles", s.handleListBundles)
	s.mux.HandleFunc("GET /api/bundles/{id}", s.handleGetBundle)
	s.mux.HandleFunc("POST /api/bundles/{id}/replace", s.handleReplaceBundle)
}

func (s *Server) handleReviewWorkbench(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(reviewWorkbench)
}

// handleHealth 健康检查。
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}

// handleStats 全局统计。
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	st, err := s.app.Stats()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// 通用 JSON 读写。
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode response: %v", err)
	}
}

func writeErr(w http.ResponseWriter, err error) {
	code := statusFromErr(err)
	// 审查版本冲突：连同已有最新决定作为冲突上下文明确返回，陈旧审查不覆盖已有结论。
	var ce *model.ConflictError
	if errors.As(err, &ce) {
		writeJSON(w, code, map[string]any{
			"error":    err.Error(),
			"conflict": ce.Detail,
		})
		return
	}
	writeJSON(w, code, map[string]any{"error": err.Error()})
}

// statusFromErr 把领域错误映射到 HTTP 状态码。
func statusFromErr(err error) int {
	switch {
	case err == nil:
		return http.StatusOK
	case err == model.ErrNotFound:
		return http.StatusNotFound
	case errors.Is(err, model.ErrConflict):
		return http.StatusConflict
	case err == model.ErrImmutableBundle:
		return http.StatusConflict
	case err == model.ErrInvalidState,
		err == model.ErrFrozen,
		err == model.ErrExpired,
		err == model.ErrCrossSnapshot,
		err == model.ErrClockCycle,
		err == model.ErrEmptyCoverage,
		err == model.ErrUnknownEndpoint,
		err == model.ErrSelfConnect,
		err == model.ErrDuplicateDraft:
		return http.StatusUnprocessableEntity
	case err == model.ErrInvalidInput:
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

func pathValue(r *http.Request, key string) string {
	return r.PathValue(key)
}
