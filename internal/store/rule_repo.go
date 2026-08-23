package store

import (
	"database/sql"
	"fmt"

	"task166-timingqa/internal/model"
)

// CreateRule 写入规则，初始状态 draft。
func (s *Store) CreateRule(r *model.Rule) error {
	_, err := s.db.Exec(
		`INSERT INTO rules(id,snapshot_id,type,from_ref,to_ref,clock_ref,cycles,max_delay_ps,
			reason,text,hash,status,version,created_at,updated_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		r.ID, r.SnapshotID, r.Type, r.FromRef, r.ToRef, r.ClockRef, r.Cycles, r.MaxDelayPS,
		r.Reason, r.Text, r.Hash, r.Status, r.Version, now(), now())
	if err != nil {
		return fmt.Errorf("create rule: %w", err)
	}
	return nil
}

// GetRuleByHash 在同一快照内按文本哈希查规则（幂等：重复提交返回既有草稿）。
func (s *Store) GetRuleByHash(snapshotID, hash string) (*model.Rule, error) {
	return s.getRule(`SELECT id,snapshot_id,type,from_ref,to_ref,clock_ref,cycles,max_delay_ps,
		reason,text,hash,status,version,created_at,updated_at FROM rules WHERE snapshot_id=? AND hash=?`, snapshotID, hash)
}

// GetRule 按 ID 查规则。
func (s *Store) GetRule(id string) (*model.Rule, error) {
	return s.getRule(`SELECT id,snapshot_id,type,from_ref,to_ref,clock_ref,cycles,max_delay_ps,
		reason,text,hash,status,version,created_at,updated_at FROM rules WHERE id=?`, id)
}

func (s *Store) getRule(query string, args ...any) (*model.Rule, error) {
	row := s.db.QueryRow(query, args...)
	var r model.Rule
	var created, updated string
	if err := row.Scan(&r.ID, &r.SnapshotID, &r.Type, &r.FromRef, &r.ToRef, &r.ClockRef,
		&r.Cycles, &r.MaxDelayPS, &r.Reason, &r.Text, &r.Hash, &r.Status, &r.Version,
		&created, &updated); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	r.CreatedAt = parseTime(created)
	r.UpdatedAt = parseTime(updated)
	return &r, nil
}

// ListRules 列出快照下所有规则。
func (s *Store) ListRules(snapshotID string) ([]model.Rule, error) {
	rows, err := s.db.Query(
		`SELECT id,snapshot_id,type,from_ref,to_ref,clock_ref,cycles,max_delay_ps,
			reason,text,hash,status,version,created_at,updated_at
		 FROM rules WHERE snapshot_id=? ORDER BY created_at DESC`, snapshotID)
	if err != nil {
		return nil, fmt.Errorf("list rules: %w", err)
	}
	defer rows.Close()
	var out []model.Rule
	for rows.Next() {
		var r model.Rule
		var created, updated string
		if err := rows.Scan(&r.ID, &r.SnapshotID, &r.Type, &r.FromRef, &r.ToRef, &r.ClockRef,
			&r.Cycles, &r.MaxDelayPS, &r.Reason, &r.Text, &r.Hash, &r.Status, &r.Version,
			&created, &updated); err != nil {
			return nil, err
		}
		r.CreatedAt = parseTime(created)
		r.UpdatedAt = parseTime(updated)
		out = append(out, r)
	}
	return out, rows.Err()
}

// UpdateRuleStatus 更新规则状态并递增版本。
func (s *Store) UpdateRuleStatus(id, status string) error {
	if status == model.RulePending {
		status = model.RuleDraft
	}
	res, err := s.db.Exec(
		`UPDATE rules SET status=?, version=version+1, updated_at=? WHERE id=?`,
		status, now(), id)
	if err != nil {
		return fmt.Errorf("update rule status: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.ErrNotFound
	}
	return nil
}

// ListRulesByIDs 按 ID 集合批量取规则（保持传入顺序）。
func (s *Store) ListRulesByIDs(ids []string) ([]model.Rule, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	query := `SELECT id,snapshot_id,type,from_ref,to_ref,clock_ref,cycles,max_delay_ps,
		reason,text,hash,status,version,created_at,updated_at FROM rules WHERE id IN (`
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
		return nil, fmt.Errorf("list rules by ids: %w", err)
	}
	defer rows.Close()
	byID := map[string]model.Rule{}
	for rows.Next() {
		var r model.Rule
		var created, updated string
		if err := rows.Scan(&r.ID, &r.SnapshotID, &r.Type, &r.FromRef, &r.ToRef, &r.ClockRef,
			&r.Cycles, &r.MaxDelayPS, &r.Reason, &r.Text, &r.Hash, &r.Status, &r.Version,
			&created, &updated); err != nil {
			return nil, err
		}
		r.CreatedAt = parseTime(created)
		r.UpdatedAt = parseTime(updated)
		byID[r.ID] = r
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]model.Rule, 0, len(ids))
	for _, id := range ids {
		if r, ok := byID[id]; ok {
			out = append(out, r)
		}
	}
	return out, nil
}

// CountRules 统计快照规则数。
func (s *Store) CountRules(snapshotID string) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM rules WHERE snapshot_id=?`, snapshotID).Scan(&n)
	return n, err
}

// CountRulesStatus 统计快照指定状态的规则数。
func (s *Store) CountRulesStatus(snapshotID, status string) (int, error) {
	var n int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM rules WHERE snapshot_id=? AND status=?`, snapshotID, status).Scan(&n)
	return n, err
}

// CountRulesAll 统计全局规则数。
func (s *Store) CountRulesAll() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM rules`).Scan(&n)
	return n, err
}
