package service

import (
	"time"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/timing"
)

// SnapshotService 管理设计快照生命周期。
type SnapshotService struct {
	repo SnapshotRepo
	graph GraphRepo
	now   func() time.Time
}

// NewSnapshotService 构建快照服务。
func NewSnapshotService(r SnapshotRepo, g GraphRepo) *SnapshotService {
	return &SnapshotService{repo: r, graph: g, now: func() time.Time { return time.Now().UTC() }}
}

// Create 创建快照（初始状态 parsing）。
func (s *SnapshotService) Create(name, description, designText string) (*model.Snapshot, error) {
	if name == "" {
		return nil, model.ErrInvalidInput
	}
	sn := &model.Snapshot{
		ID:          model.NewID(),
		Name:        name,
		DesignHash:  DesignHash(designText),
		Status:      model.SnapshotParsing,
		Description: description,
		CreatedAt:   s.now(),
	}
	if err := s.repo.CreateSnapshot(sn); err != nil {
		return nil, err
	}
	return sn, nil
}

// Get 取快照。
func (s *SnapshotService) Get(id string) (*model.Snapshot, error) {
	return s.repo.GetSnapshot(id)
}

// List 列快照。
func (s *SnapshotService) List() ([]model.Snapshot, error) {
	return s.repo.ListSnapshots()
}

// MarkReviewing 连接图就绪后置为可审查。
func (s *SnapshotService) MarkReviewing(id string) error {
	sn, err := s.repo.GetSnapshot(id)
	if err != nil {
		return err
	}
	switch sn.Status {
	case model.SnapshotParsing:
		return s.repo.UpdateSnapshotStatus(id, model.SnapshotReviewing)
	case model.SnapshotReviewing:
		return nil
	default:
		return model.ErrInvalidState
	}
}

// Freeze 冻结快照：此后不接受修改（规则仍可提交，但连接图不可变）。
func (s *SnapshotService) Freeze(id string) error {
	sn, err := s.repo.GetSnapshot(id)
	if err != nil {
		return err
	}
	switch sn.Status {
	case model.SnapshotReviewing, model.SnapshotParsing:
		return s.repo.UpdateSnapshotStatus(id, model.SnapshotFrozen)
	default:
		return model.ErrInvalidState
	}
}

// Expire 过期快照。
func (s *SnapshotService) Expire(id string) error {
	sn, err := s.repo.GetSnapshot(id)
	if err != nil {
		return err
	}
	switch sn.Status {
	case model.SnapshotFrozen, model.SnapshotReviewing:
		return s.repo.UpdateSnapshotStatus(id, model.SnapshotExpired)
	default:
		return model.ErrInvalidState
	}
}

// Detail 组装快照详情（含拓扑）。
func (s *SnapshotService) Detail(id string) (*model.SnapshotDetail, error) {
	sn, err := s.repo.GetSnapshot(id)
	if err != nil {
		return nil, err
	}
	d := &model.SnapshotDetail{Snapshot: *sn}
	if d.Clocks, err = s.graph.ListClocks(id); err != nil {
		return nil, err
	}
	if d.Nodes, err = s.graph.ListNodes(id); err != nil {
		return nil, err
	}
	if d.Edges, err = s.graph.ListEdges(id); err != nil {
		return nil, err
	}
	return d, nil
}

// BuildGraph 从存储重建内存时序图。
func (s *SnapshotService) BuildGraph(id string) (*timing.Graph, error) {
	nodes, err := s.graph.ListNodes(id)
	if err != nil {
		return nil, err
	}
	edges, err := s.graph.ListEdges(id)
	if err != nil {
		return nil, err
	}
	clocks, err := s.graph.ListClocks(id)
	if err != nil {
		return nil, err
	}
	g := timing.NewGraph(nodes, edges, clocks)
	g.SnapshotID = id
	return g, nil
}
