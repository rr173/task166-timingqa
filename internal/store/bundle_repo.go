package store

import (
	"database/sql"
	"fmt"
	"time"

	"task166-timingqa/internal/model"
)

// UpsertCursor 创建或更新快照的枚举游标。
func (s *Store) UpsertCursor(c *model.Cursor) error {
	done := 0
	if c.Done {
		done = 1
	}
	_, err := s.db.Exec(
		`INSERT INTO cursors(id,snapshot_id,position,total,done,updated_at)
		 VALUES(?,?,?,?,?,?)
		 ON CONFLICT(snapshot_id) DO UPDATE SET
			position=excluded.position, total=excluded.total,
			done=excluded.done, updated_at=excluded.updated_at`,
		c.ID, c.SnapshotID, c.Position, c.Total, done, now())
	if err != nil {
		return fmt.Errorf("upsert cursor: %w", err)
	}
	return nil
}

// GetCursor 读取快照游标（不存在返回 nil）。
func (s *Store) GetCursor(snapshotID string) (*model.Cursor, error) {
	row := s.db.QueryRow(
		`SELECT id,snapshot_id,position,total,done,updated_at FROM cursors WHERE snapshot_id=?`,
		snapshotID)
	var c model.Cursor
	var done int
	var updated string
	if err := row.Scan(&c.ID, &c.SnapshotID, &c.Position, &c.Total, &done, &updated); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	c.Done = done == 1
	c.UpdatedAt = parseTime(updated)
	return &c, nil
}

// CreateBundle 写入约束包。
func (s *Store) CreateBundle(b *model.Bundle) error {
	_, err := s.db.Exec(
		`INSERT INTO bundles(id,snapshot_id,name,design_hash,rule_ids,status,issued_at,superseded_by,created_at)
		 VALUES(?,?,?,?,?,?,?,?,?)`,
		b.ID, b.SnapshotID, b.Name, b.DesignHash, joinIDs(b.RuleIDs), b.Status,
		nilTimeStr(b.IssuedAt), b.SupersededBy, now())
	if err != nil {
		return fmt.Errorf("create bundle: %w", err)
	}
	return nil
}

// GetBundle 按 ID 读约束包。
func (s *Store) GetBundle(id string) (*model.Bundle, error) {
	row := s.db.QueryRow(
		`SELECT id,snapshot_id,name,design_hash,rule_ids,status,issued_at,superseded_by,created_at
		 FROM bundles WHERE id=?`, id)
	b, err := scanBundle(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	return b, err
}

func scanBundle(r rowScanner) (*model.Bundle, error) {
	var b model.Bundle
	var issued sql.NullString
	var ruleIDs, created string
	err := r.Scan(&b.ID, &b.SnapshotID, &b.Name, &b.DesignHash, &ruleIDs, &b.Status,
		&issued, &b.SupersededBy, &created)
	if err != nil {
		return nil, err
	}
	b.RuleIDs = splitIDs(ruleIDs)
	b.CreatedAt = parseTime(created)
	if issued.Valid {
		t := parseTime(issued.String)
		b.IssuedAt = &t
	}
	return &b, nil
}

// ListBundles 列出全部约束包。
func (s *Store) ListBundles() ([]model.Bundle, error) {
	rows, err := s.db.Query(
		`SELECT id,snapshot_id,name,design_hash,rule_ids,status,issued_at,superseded_by,created_at
		 FROM bundles ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list bundles: %w", err)
	}
	defer rows.Close()
	var out []model.Bundle
	for rows.Next() {
		b, err := scanBundle(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *b)
	}
	return out, rows.Err()
}

// UpdateBundleIssued 标记约束包为已签发。
func (s *Store) UpdateBundleIssued(id string) error {
	res, err := s.db.Exec(
		`UPDATE bundles SET status=?, issued_at=? WHERE id=? AND status=?`,
		model.BundleIssued, now(), id, model.BundleBuilding)
	if err != nil {
		return fmt.Errorf("issue bundle: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		// 可能已是 issued（不可重复签发）或不存在
		b, berr := s.GetBundle(id)
		if berr != nil {
			return berr
		}
		if b.Status == model.BundleIssued {
			return model.ErrImmutableBundle
		}
		return model.ErrInvalidState
	}
	return nil
}

// SupersedeBundle 将旧包标记为被替代。
func (s *Store) SupersedeBundle(oldID, newID string) error {
	res, err := s.db.Exec(
		`UPDATE bundles SET status=?, superseded_by=? WHERE id=? AND status=?`,
		model.BundleSuperseded, newID, oldID, model.BundleIssued)
	if err != nil {
		return fmt.Errorf("supersede bundle: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.ErrInvalidState
	}
	return nil
}

// CountBundles / CountIssued 统计。
func (s *Store) CountBundles() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM bundles`).Scan(&n)
	return n, err
}

func (s *Store) CountIssuedBundles() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM bundles WHERE status=?`, model.BundleIssued).Scan(&n)
	return n, err
}

func nilTimeStr(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC().Format(time.RFC3339)
}
