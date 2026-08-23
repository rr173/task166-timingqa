package store

import (
	"database/sql"
	"fmt"

	"task166-timingqa/internal/model"
)

// CreateClock 写入时钟域。
func (s *Store) CreateClock(c *model.ClockDomain) error {
	_, err := s.db.Exec(
		`INSERT INTO clock_domains(id,snapshot_id,name,frequency,phase,kind,parent_id)
		 VALUES(?,?,?,?,?,?,?)`,
		c.ID, c.SnapshotID, c.Name, c.Frequency, c.Phase, c.Kind, c.ParentID)
	if err != nil {
		return fmt.Errorf("create clock: %w", err)
	}
	return nil
}

// ListClocks 列出快照下所有时钟域。
func (s *Store) ListClocks(snapshotID string) ([]model.ClockDomain, error) {
	rows, err := s.db.Query(
		`SELECT id,snapshot_id,name,frequency,phase,kind,parent_id
		 FROM clock_domains WHERE snapshot_id=? ORDER BY name`, snapshotID)
	if err != nil {
		return nil, fmt.Errorf("list clocks: %w", err)
	}
	defer rows.Close()
	var out []model.ClockDomain
	for rows.Next() {
		var c model.ClockDomain
		if err := rows.Scan(&c.ID, &c.SnapshotID, &c.Name, &c.Frequency, &c.Phase, &c.Kind, &c.ParentID); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// GetClockByName 按快照 + 名称查时钟域。
func (s *Store) GetClockByName(snapshotID, name string) (*model.ClockDomain, error) {
	row := s.db.QueryRow(
		`SELECT id,snapshot_id,name,frequency,phase,kind,parent_id
		 FROM clock_domains WHERE snapshot_id=? AND name=?`, snapshotID, name)
	var c model.ClockDomain
	if err := row.Scan(&c.ID, &c.SnapshotID, &c.Name, &c.Frequency, &c.Phase, &c.Kind, &c.ParentID); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

// CreateNode 写入图节点。
func (s *Store) CreateNode(n *model.GraphNode) error {
	critical := 0
	if n.Critical {
		critical = 1
	}
	_, err := s.db.Exec(
		`INSERT INTO graph_nodes(id,snapshot_id,name,kind,clock_id,critical,metadata)
		 VALUES(?,?,?,?,?,?,?)`,
		n.ID, n.SnapshotID, n.Name, n.Kind, n.ClockID, critical, n.Metadata)
	if err != nil {
		return fmt.Errorf("create node: %w", err)
	}
	return nil
}

// GetNodeByName 按快照 + 名称查节点。
func (s *Store) GetNodeByName(snapshotID, name string) (*model.GraphNode, error) {
	row := s.db.QueryRow(
		`SELECT id,snapshot_id,name,kind,clock_id,critical,metadata
		 FROM graph_nodes WHERE snapshot_id=? AND name=?`, snapshotID, name)
	var n model.GraphNode
	var critical int
	if err := row.Scan(&n.ID, &n.SnapshotID, &n.Name, &n.Kind, &n.ClockID, &critical, &n.Metadata); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	n.Critical = critical == 1
	return &n, nil
}

// GetNode 按 ID 查节点。
func (s *Store) GetNode(id string) (*model.GraphNode, error) {
	row := s.db.QueryRow(
		`SELECT id,snapshot_id,name,kind,clock_id,critical,metadata
		 FROM graph_nodes WHERE id=?`, id)
	var n model.GraphNode
	var critical int
	if err := row.Scan(&n.ID, &n.SnapshotID, &n.Name, &n.Kind, &n.ClockID, &critical, &n.Metadata); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	n.Critical = critical == 1
	return &n, nil
}

// ListNodes 列出快照下所有节点。
func (s *Store) ListNodes(snapshotID string) ([]model.GraphNode, error) {
	rows, err := s.db.Query(
		`SELECT id,snapshot_id,name,kind,clock_id,critical,metadata
		 FROM graph_nodes WHERE snapshot_id=? ORDER BY name`, snapshotID)
	if err != nil {
		return nil, fmt.Errorf("list nodes: %w", err)
	}
	defer rows.Close()
	var out []model.GraphNode
	for rows.Next() {
		var n model.GraphNode
		var critical int
		if err := rows.Scan(&n.ID, &n.SnapshotID, &n.Name, &n.Kind, &n.ClockID, &critical, &n.Metadata); err != nil {
			return nil, err
		}
		n.Critical = critical == 1
		out = append(out, n)
	}
	return out, rows.Err()
}

// CreateEdge 写入边。
func (s *Store) CreateEdge(e *model.Edge) error {
	isClock := 0
	if e.IsClock {
		isClock = 1
	}
	_, err := s.db.Exec(
		`INSERT INTO graph_edges(id,snapshot_id,from_id,to_id,delay_ps,is_clock)
		 VALUES(?,?,?,?,?,?)`,
		e.ID, e.SnapshotID, e.FromID, e.ToID, e.DelayPS, isClock)
	if err != nil {
		return fmt.Errorf("create edge: %w", err)
	}
	return nil
}

// ListEdges 列出快照下所有数据边（非时钟边）。
func (s *Store) ListEdges(snapshotID string) ([]model.Edge, error) {
	rows, err := s.db.Query(
		`SELECT id,snapshot_id,from_id,to_id,delay_ps,is_clock
		 FROM graph_edges WHERE snapshot_id=? AND is_clock=0 ORDER BY id`, snapshotID)
	if err != nil {
		return nil, fmt.Errorf("list edges: %w", err)
	}
	defer rows.Close()
	var out []model.Edge
	for rows.Next() {
		var e model.Edge
		var isClock int
		if err := rows.Scan(&e.ID, &e.SnapshotID, &e.FromID, &e.ToID, &e.DelayPS, &isClock); err != nil {
			return nil, err
		}
		e.IsClock = isClock == 1
		out = append(out, e)
	}
	return out, rows.Err()
}

// CountNodes / CountEdges 统计。
func (s *Store) CountNodes(snapshotID string) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM graph_nodes WHERE snapshot_id=?`, snapshotID).Scan(&n)
	return n, err
}

func (s *Store) CountEdges(snapshotID string) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM graph_edges WHERE snapshot_id=?`, snapshotID).Scan(&n)
	return n, err
}
