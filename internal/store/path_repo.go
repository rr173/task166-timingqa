package store

import (
	"database/sql"
	"fmt"

	"task166-timingqa/internal/model"
)

// CreateDecision 写入审查决定。
func (s *Store) CreateDecision(d *model.Decision) error {
	_, err := s.db.Exec(
		`INSERT INTO decisions(id,rule_id,rule_version,status,reviewer,comment,created_at)
		 VALUES(?,?,?,?,?,?,?)`,
		d.ID, d.RuleID, d.RuleVer, d.Status, d.Reviewer, d.Comment, now())
	if err != nil {
		return fmt.Errorf("create decision: %w", err)
	}
	return nil
}

// ListDecisionsByRule 列出规则的全部审查历史。
func (s *Store) ListDecisionsByRule(ruleID string) ([]model.Decision, error) {
	rows, err := s.db.Query(
		`SELECT id,rule_id,rule_version,status,reviewer,comment,created_at
		 FROM decisions WHERE rule_id=? ORDER BY created_at ASC`, ruleID)
	if err != nil {
		return nil, fmt.Errorf("list decisions: %w", err)
	}
	defer rows.Close()
	var out []model.Decision
	for rows.Next() {
		var d model.Decision
		var created string
		if err := rows.Scan(&d.ID, &d.RuleID, &d.RuleVer, &d.Status, &d.Reviewer, &d.Comment, &created); err != nil {
			return nil, err
		}
		d.CreatedAt = parseTime(created)
		out = append(out, d)
	}
	return out, rows.Err()
}

// LatestDecision 返回规则最新决定（无则为 nil）。
func (s *Store) LatestDecision(ruleID string) (*model.Decision, error) {
	row := s.db.QueryRow(
		`SELECT id,rule_id,rule_version,status,reviewer,comment,created_at
		 FROM decisions WHERE rule_id=? ORDER BY created_at DESC LIMIT 1`, ruleID)
	var d model.Decision
	var created string
	if err := row.Scan(&d.ID, &d.RuleID, &d.RuleVer, &d.Status, &d.Reviewer, &d.Comment, &created); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	d.CreatedAt = parseTime(created)
	return &d, nil
}

// CountPendingReviews 统计待确认决定数（全局）。
func (s *Store) CountPendingReviews() (int, error) {
	var n int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM decisions WHERE status=?`, model.DecisionPending).Scan(&n)
	return n, err
}

// CountDecisions 统计规则决定数。
func (s *Store) CountDecisions(ruleID string) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM decisions WHERE rule_id=?`, ruleID).Scan(&n)
	return n, err
}

// CreatePath 写入一条枚举出的路径。
func (s *Store) CreatePath(p *model.Path) error {
	cross, crit := 0, 0
	if p.CrossClock {
		cross = 1
	}
	if p.Critical {
		crit = 1
	}
	_, err := s.db.Exec(
		`INSERT INTO paths(id,snapshot_id,from_node_id,from_clock_id,to_node_id,to_clock_id,
			cross_clock,critical,delay_ps,hop_count,status,covered_by,nodes,proof,created_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		p.ID, p.SnapshotID, p.FromNodeID, p.FromClockID, p.ToNodeID, p.ToClockID,
		cross, crit, p.DelayPS, p.HopCount, p.Status, joinIDs(p.CoveredBy), joinIDs(p.Nodes),
		p.Proof, now())
	if err != nil {
		return fmt.Errorf("create path: %w", err)
	}
	return nil
}

// GetPath 按 ID 查路径。
func (s *Store) GetPath(id string) (*model.Path, error) {
	row := s.db.QueryRow(
		`SELECT id,snapshot_id,from_node_id,from_clock_id,to_node_id,to_clock_id,
			cross_clock,critical,delay_ps,hop_count,status,covered_by,nodes,proof,created_at
		 FROM paths WHERE id=?`, id)
	p, err := scanPath(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	return p, err
}

func scanPath(r rowScanner) (*model.Path, error) {
	var p model.Path
	var cross, crit int
	var covered, nodes, created string
	err := r.Scan(&p.ID, &p.SnapshotID, &p.FromNodeID, &p.FromClockID, &p.ToNodeID, &p.ToClockID,
		&cross, &crit, &p.DelayPS, &p.HopCount, &p.Status, &covered, &nodes, &p.Proof, &created)
	if err != nil {
		return nil, err
	}
	p.CrossClock = cross == 1
	p.Critical = crit == 1
	p.CoveredBy = splitIDs(covered)
	p.Nodes = splitIDs(nodes)
	p.CreatedAt = parseTime(created)
	return &p, nil
}

// ListPaths 列出快照下路径，可按状态过滤。
func (s *Store) ListPaths(snapshotID, status string, limit int) ([]model.Path, error) {
	query := `SELECT id,snapshot_id,from_node_id,from_clock_id,to_node_id,to_clock_id,
		cross_clock,critical,delay_ps,hop_count,status,covered_by,nodes,proof,created_at
		FROM paths WHERE snapshot_id=?`
	args := []any{snapshotID}
	if status != "" {
		query += " AND status=?"
		args = append(args, status)
	}
	query += " ORDER BY delay_ps DESC"
	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list paths: %w", err)
	}
	defer rows.Close()
	var out []model.Path
	for rows.Next() {
		p, err := scanPath(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

// UpdatePathStatus 更新路径状态。
func (s *Store) UpdatePathStatus(id, status string) error {
	res, err := s.db.Exec(`UPDATE paths SET status=? WHERE id=?`, status, id)
	if err != nil {
		return fmt.Errorf("update path status: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.ErrNotFound
	}
	return nil
}

// UpdatePathProof 更新路径覆盖证明。
func (s *Store) UpdatePathProof(id, status string, coveredBy []string, proof string) error {
	if status == "masked" {
		status = model.PathProven
	}
	res, err := s.db.Exec(
		`UPDATE paths SET status=?, covered_by=?, proof=? WHERE id=?`,
		status, joinIDs(coveredBy), proof, id)
	if err != nil {
		return fmt.Errorf("update path proof: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.ErrNotFound
	}
	return nil
}

// CountPaths 统计快照路径数。
func (s *Store) CountPaths(snapshotID string) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM paths WHERE snapshot_id=?`, snapshotID).Scan(&n)
	return n, err
}

// CountPathsStatus 统计快照指定状态路径数。
func (s *Store) CountPathsStatus(snapshotID, status string) (int, error) {
	var n int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM paths WHERE snapshot_id=? AND status=?`, snapshotID, status).Scan(&n)
	return n, err
}

// CountPathsAll 统计全局路径数。
func (s *Store) CountPathsAll() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM paths`).Scan(&n)
	return n, err
}

// GetPathsByIDs 按 ID 集合批量取路径。
func (s *Store) GetPathsByIDs(ids []string) ([]model.Path, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	query := `SELECT id,snapshot_id,from_node_id,from_clock_id,to_node_id,to_clock_id,
		cross_clock,critical,delay_ps,hop_count,status,covered_by,nodes,proof,created_at
		FROM paths WHERE id IN (`
	args := make([]any, 0, len(ids))
	for i, id := range ids {
		if i > 0 {
			query += ","
		}
		query += "?"
		args = append(args, id)
	}
	query += ")"
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("get paths by ids: %w", err)
	}
	defer rows.Close()
	var out []model.Path
	for rows.Next() {
		p, err := scanPath(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}
