package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"task166-timingqa/internal/model"
)

// handleCreateSnapshot 创建设计快照。
func (s *Server) handleCreateSnapshot(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Design      string `json:"design"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, model.ErrInvalidInput)
		return
	}
	sn, err := s.app.Snapshot.Create(req.Name, req.Description, req.Design)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, sn)
}

// handleListSnapshots 列出快照。
func (s *Server) handleListSnapshots(w http.ResponseWriter, r *http.Request) {
	snaps, err := s.app.Snapshot.List()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, snaps)
}

// handleGetSnapshot 取单个快照。
func (s *Server) handleGetSnapshot(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	sn, err := s.app.Snapshot.Get(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sn)
}

// handleLoadDesign 载入设计文本（时钟/节点/边落库），完成后可置为可审查。
func (s *Server) handleLoadDesign(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	var req struct {
		Design string `json:"design"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, model.ErrInvalidInput)
		return
	}
	sn, err := s.app.Snapshot.Get(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	if sn.Status == model.SnapshotFrozen {
		writeErr(w, model.ErrFrozen)
		return
	}
	if sn.Status == model.SnapshotExpired {
		writeErr(w, model.ErrExpired)
		return
	}
	d, err := s.app.LoadDesign(id, req.Design)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"clocks": len(d.Clocks),
		"nodes":  len(d.Nodes),
		"edges":  len(d.Edges),
	})
}

// handleMarkReviewable 置快照为可审查。
func (s *Server) handleMarkReviewable(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	if err := s.app.Snapshot.MarkReviewing(id); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": model.SnapshotReviewing})
}

// handleFreezeSnapshot 冻结快照。
func (s *Server) handleFreezeSnapshot(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	if err := s.app.Snapshot.Freeze(id); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": model.SnapshotFrozen})
}

// handleExpireSnapshot 过期快照。
func (s *Server) handleExpireSnapshot(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	if err := s.app.Snapshot.Expire(id); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": model.SnapshotExpired})
}

// handleSnapshotDetail 快照拓扑详情（时钟/节点/边）。
func (s *Server) handleSnapshotDetail(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	d, err := s.app.Snapshot.Detail(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// handleListClocks 列出时钟域。
func (s *Server) handleListClocks(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	clocks, err := s.app.Store.ListClocks(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, clocks)
}

// handleCreateClock 手动添加时钟域。
func (s *Server) handleCreateClock(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	var req struct {
		Name      string  `json:"name"`
		Frequency float64 `json:"frequency"`
		Phase     float64 `json:"phase"`
		Kind      string  `json:"kind"`
		ParentID  string  `json:"parent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, model.ErrInvalidInput)
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		writeErr(w, model.ErrInvalidInput)
		return
	}
	kind := req.Kind
	if kind == "" {
		kind = model.ClockPrimary
	}
	c := &model.ClockDomain{
		ID:        model.NewID(),
		SnapshotID: id,
		Name:      strings.TrimSpace(req.Name),
		Frequency: req.Frequency,
		Phase:     req.Phase,
		Kind:      kind,
		ParentID:  req.ParentID,
	}
	if err := s.app.Store.CreateClock(c); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

// handleListNodes 列出节点。
func (s *Server) handleListNodes(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	nodes, err := s.app.Store.ListNodes(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, nodes)
}

// handleCreateNode 手动添加节点。
func (s *Server) handleCreateNode(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	var req struct {
		Name     string `json:"name"`
		Kind     string `json:"kind"`
		ClockID  string `json:"clock_id"`
		Critical bool   `json:"critical"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, model.ErrInvalidInput)
		return
	}
	switch req.Kind {
	case model.NodePort, model.NodeReg, model.NodeComb:
	default:
		writeErr(w, model.ErrInvalidInput)
		return
	}
	n := &model.GraphNode{
		ID:         model.NewID(),
		SnapshotID: id,
		Name:       strings.TrimSpace(req.Name),
		Kind:       req.Kind,
		ClockID:    req.ClockID,
		Critical:   req.Critical,
	}
	if err := s.app.Store.CreateNode(n); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, n)
}

// handleCreateEdge 手动添加边。
func (s *Server) handleCreateEdge(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	var req struct {
		FromID  string `json:"from_id"`
		ToID    string `json:"to_id"`
		DelayPS int64  `json:"delay_ps"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, model.ErrInvalidInput)
		return
	}
	if req.FromID == "" || req.ToID == "" {
		writeErr(w, model.ErrInvalidInput)
		return
	}
	e := &model.Edge{
		ID:         model.NewID(),
		SnapshotID: id,
		FromID:     req.FromID,
		ToID:       req.ToID,
		DelayPS:    req.DelayPS,
	}
	if err := s.app.Store.CreateEdge(e); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, e)
}

// handleEnumerate 触发一轮路径枚举。
func (s *Server) handleEnumerate(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	var req struct {
		Batch int `json:"batch"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	cur, added, err := s.app.Path.Enumerate(id, req.Batch)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"cursor":   cur,
		"added":    added,
		"position": cur.Position,
		"total":    cur.Total,
		"done":     cur.Done,
		"time":     time.Now().UTC().Format(time.RFC3339),
	})
}

// handleAnalyze 对全量路径做规则匹配与遮蔽分析。
func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	b, err := s.app.Path.Analyze(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

// handleListPaths 列出路径。
func (s *Server) handleListPaths(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	status := r.URL.Query().Get("status")
	limit := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	paths, err := s.app.Path.List(id, status, limit)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, paths)
}

// handleGetPath 取单条路径。
func (s *Server) handleGetPath(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	p, err := s.app.Path.Path(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// handlePathProof 取路径覆盖证明。
func (s *Server) handlePathProof(w http.ResponseWriter, r *http.Request) {
	id := pathValue(r, "id")
	pr, err := s.app.Path.Proof(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pr)
}
