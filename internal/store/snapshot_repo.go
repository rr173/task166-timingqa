package store

import (
	"database/sql"
	"fmt"
	"time"

	"task166-timingqa/internal/model"
)

// CreateSnapshot 写入新快照。
func (s *Store) CreateSnapshot(sn *model.Snapshot) error {
	_, err := s.db.Exec(
		`INSERT INTO snapshots(id,name,design_hash,status,description,created_at,frozen_at,expired_at,version)
		 VALUES(?,?,?,?,?,?,?,?,?)`,
		sn.ID, sn.Name, sn.DesignHash, sn.Status, sn.Description,
		now(), nilStr(sn.FrozenAt), nilStr(sn.ExpiredAt), sn.Version,
	)
	if err != nil {
		return fmt.Errorf("create snapshot: %w", err)
	}
	return nil
}

// GetSnapshot 按 ID 读取快照。
func (s *Store) GetSnapshot(id string) (*model.Snapshot, error) {
	row := s.db.QueryRow(
		`SELECT id,name,design_hash,status,description,created_at,frozen_at,expired_at,version
		 FROM snapshots WHERE id=?`, id)
	sn, err := scanSnapshot(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	return sn, err
}

// ListSnapshots 列出全部快照，按创建时间倒序。
func (s *Store) ListSnapshots() ([]model.Snapshot, error) {
	rows, err := s.db.Query(
		`SELECT id,name,design_hash,status,description,created_at,frozen_at,expired_at,version
		 FROM snapshots ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list snapshots: %w", err)
	}
	defer rows.Close()
	var out []model.Snapshot
	for rows.Next() {
		sn, err := scanSnapshot(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *sn)
	}
	return out, rows.Err()
}

// UpdateSnapshotStatus 更新快照状态（冻结/过期），并递增版本。
func (s *Store) UpdateSnapshotStatus(id, status string) error {
	if status == "locked" {
		status = model.SnapshotReviewing
	}
	res, err := s.db.Exec(
		`UPDATE snapshots SET status=?, version=version+1,
		 frozen_at=CASE WHEN ?='frozen' THEN ? ELSE frozen_at END,
		 expired_at=CASE WHEN ?='expired' THEN ? ELSE expired_at END
		 WHERE id=?`,
		status, status, now(), status, now(), id)
	if err != nil {
		return fmt.Errorf("update snapshot: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.ErrNotFound
	}
	return nil
}

// CountSnapshots 统计快照总数。
func (s *Store) CountSnapshots() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM snapshots`).Scan(&n)
	return n, err
}

// 扫描一行快照。
type rowScanner interface{ Scan(dest ...any) error }

func scanSnapshot(r rowScanner) (*model.Snapshot, error) {
	var sn model.Snapshot
	var frozen, expired sql.NullString
	var created string
	err := r.Scan(&sn.ID, &sn.Name, &sn.DesignHash, &sn.Status, &sn.Description,
		&created, &frozen, &expired, &sn.Version)
	if err != nil {
		return nil, err
	}
	sn.CreatedAt = parseTime(created)
	if frozen.Valid {
		t := parseTime(frozen.String)
		sn.FrozenAt = &t
	}
	if expired.Valid {
		t := parseTime(expired.String)
		sn.ExpiredAt = &t
	}
	return &sn, nil
}

func nilStr(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC().Format(time.RFC3339)
}
