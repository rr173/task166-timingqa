package service

import (
	"strings"
	"time"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/timing"
)

// RuleService 管理例外规则的提交、校验与查询。
type RuleService struct {
	repo  RuleRepo
	paths PathRepo
	graph GraphRepo
	snap  SnapshotRepo
	now   func() time.Time
}

// NewRuleService 构建规则服务。
func NewRuleService(r RuleRepo, p PathRepo, g GraphRepo, s SnapshotRepo) *RuleService {
	return &RuleService{repo: r, paths: p, graph: g, snap: s, now: func() time.Time { return time.Now().UTC() }}
}

// RuleInput 是规则提交请求。
type RuleInput struct {
	SnapshotID string `json:"snapshot_id"`
	Type       string `json:"type"`
	FromRef    string `json:"from_ref"`
	ToRef      string `json:"to_ref"`
	ClockRef   string `json:"clock_ref"`
	Cycles     int    `json:"cycles"`
	MaxDelayPS int64  `json:"max_delay_ps"`
	Reason     string `json:"reason"`
}

// Submit 提交一条例外规则：
//   - 快照必须存在且未过期；
//   - 端点/时钟引用必须存在（ErrUnknownEndpoint）；
//   - 规则不得覆盖空集合（ErrEmptyCoverage，预检通过匹配判断）；
//   - 相同规则文本返回既有草稿（幂等，ErrDuplicateDraft 不适用时直接返回草稿）。
func (s *RuleService) Submit(in RuleInput) (*model.Rule, error) {
	sn, err := s.snap.GetSnapshot(in.SnapshotID)
	if err != nil {
		return nil, err
	}
	if sn.Status == model.SnapshotExpired {
		return nil, model.ErrExpired
	}
	if sn.Status != model.SnapshotReviewing && sn.Status != model.SnapshotFrozen {
		return nil, model.ErrInvalidState
	}
	if in.Type == "" {
		return nil, model.ErrInvalidInput
	}
	switch in.Type {
	case model.RuleTypeFalsePath, model.RuleTypeMulticycle, model.RuleTypeMaxDelay:
	default:
		return nil, model.ErrInvalidInput
	}
	if in.FromRef == "" || in.ToRef == "" {
		return nil, model.ErrInvalidInput
	}
	g, err := s.loadGraph(in.SnapshotID)
	if err != nil {
		return nil, err
	}
	// 端点存在性校验
	if !s.refExists(g, in.FromRef) {
		return nil, model.ErrUnknownEndpoint
	}
	if !s.refExists(g, in.ToRef) {
		return nil, model.ErrUnknownEndpoint
	}
	if in.ClockRef != "" {
		if _, ok := g.ClockByName[in.ClockRef]; !ok {
			return nil, model.ErrUnknownEndpoint
		}
	}
	// 文本与哈希：哈希参与快照标识，同一文本在不同快照是不同审查对象
	text := BuildRuleText(in)
	hash := model.NewRuleHash(in.SnapshotID, text)
	if existing, err := s.repo.GetRuleByHash(in.SnapshotID, hash); err == nil {
		// 幂等：返回本快照内既有草稿/规则（不得跨快照复用）
		return existing, nil
	}
	// 空覆盖预检：该规则是否至少匹配一条路径
	paths, err := s.paths.ListPaths(in.SnapshotID, "", 0)
	if err != nil {
		return nil, err
	}
	if len(paths) > 0 {
		matcher := timing.NewRuleMatcher(g, []model.Rule{ruleFromInput(in, hash)})
		covered := false
		for _, p := range paths {
			c, _ := matcher.MatchPath(&p)
			if len(c) > 0 {
				covered = true
				break
			}
		}
		if !covered {
			return nil, model.ErrEmptyCoverage
		}
	}
	r := ruleFromInput(in, hash)
	r.ID = model.NewID()
	r.SnapshotID = in.SnapshotID
	r.Status = model.RuleDraft
	r.Version = 1
	r.CreatedAt = s.now()
	r.UpdatedAt = r.CreatedAt
	if err := s.repo.CreateRule(&r); err != nil {
		return nil, err
	}
	return &r, nil
}

// PromoteToPending 将草稿置为待审。
func (s *RuleService) PromoteToPending(id string) error {
	r, err := s.repo.GetRule(id)
	if err != nil {
		return err
	}
	if r.Status != model.RuleDraft {
		return model.ErrInvalidState
	}
	return s.repo.UpdateRuleStatus(id, model.RulePending)
}

// Get 取规则。
func (s *RuleService) Get(id string) (*model.Rule, error) {
	return s.repo.GetRule(id)
}

// List 列快照规则。
func (s *RuleService) List(snapshotID string) ([]model.Rule, error) {
	return s.repo.ListRules(snapshotID)
}

// loadGraph 读取快照拓扑并建图。
func (s *RuleService) loadGraph(snapshotID string) (*timing.Graph, error) {
	nodes, err := s.graph.ListNodes(snapshotID)
	if err != nil {
		return nil, err
	}
	edges, err := s.graph.ListEdges(snapshotID)
	if err != nil {
		return nil, err
	}
	clocks, err := s.graph.ListClocks(snapshotID)
	if err != nil {
		return nil, err
	}
	g := timing.NewGraph(nodes, edges, clocks)
	g.SnapshotID = snapshotID
	return g, nil
}

// refExists 判断引用（节点名或 clock:时钟名）存在。
func (s *RuleService) refExists(g *timing.Graph, ref string) bool {
	if strings.HasPrefix(ref, "clock:") {
		_, ok := g.ClockByName[strings.TrimPrefix(ref, "clock:")]
		return ok
	}
	_, nodeOK := g.ByName[ref]
	_, clockOK := g.ClockByName[ref]
	return nodeOK || clockOK
}

// BuildRuleText 由输入生成规范化规则文本。
func BuildRuleText(in RuleInput) string {
	var b strings.Builder
	b.WriteString(in.Type)
	b.WriteString(" from=")
	b.WriteString(in.FromRef)
	b.WriteString(" to=")
	b.WriteString(in.ToRef)
	if in.ClockRef != "" {
		b.WriteString(" clock=")
		b.WriteString(in.ClockRef)
	}
	if in.Type == model.RuleTypeMulticycle {
		b.WriteString(" cycles=")
		b.WriteString(itoa(in.Cycles))
	}
	if in.Type == model.RuleTypeMaxDelay {
		b.WriteString(" max_delay=")
		b.WriteString(itoa64(in.MaxDelayPS))
	}
	return b.String()
}

func ruleFromInput(in RuleInput, hash string) model.Rule {
	return model.Rule{
		Type:       in.Type,
		FromRef:    in.FromRef,
		ToRef:      in.ToRef,
		ClockRef:   in.ClockRef,
		Cycles:     in.Cycles,
		MaxDelayPS: in.MaxDelayPS,
		Reason:     in.Reason,
		Text:       BuildRuleText(in),
		Hash:       hash,
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
