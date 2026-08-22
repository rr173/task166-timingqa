package timing

import (
	"task166-timingqa/internal/model"
)

// MatchResult 描述一条规则与一条路径的匹配情况。
type MatchResult struct {
	Matched bool   // 规则是否覆盖此路径
	Reason  string // 匹配/不匹配原因
}

// RuleMatcher 负责将例外规则与路径匹配。
type RuleMatcher struct {
	Graph *Graph
	Rules []model.Rule
}

// NewRuleMatcher 构建匹配器。
func NewRuleMatcher(g *Graph, rules []model.Rule) *RuleMatcher {
	return &RuleMatcher{Graph: g, Rules: rules}
}

// MatchPath 判断规则集合对单条路径的覆盖。
// 返回覆盖此路径的规则 ID 列表与未覆盖（missed）规则说明。
func (m *RuleMatcher) MatchPath(p *model.Path) (covered []string, missed []string) {
	for _, r := range m.Rules {
		res := m.matchRule(r, p)
		if res.Matched {
			covered = append(covered, r.ID)
		} else {
			missed = append(missed, r.ID)
		}
	}
	return covered, missed
}

// matchRule 单条规则匹配单条路径。
func (m *RuleMatcher) matchRule(r model.Rule, p *model.Path) MatchResult {
	fromNode := m.Graph.Nodes[p.FromNodeID]
	toNode := m.Graph.Nodes[p.ToNodeID]
	if fromNode == nil || toNode == nil {
		return MatchResult{Matched: false, Reason: "路径端点缺失"}
	}
	// from 引用
	if r.FromRef != "" && r.FromRef != "*" {
		if !m.refMatches(r.FromRef, fromNode) {
			return MatchResult{Matched: false, Reason: "起点不匹配 " + r.FromRef}
		}
	}
	// to 引用
	if r.ToRef != "" && r.ToRef != "*" {
		if !m.refMatches(r.ToRef, toNode) {
			return MatchResult{Matched: false, Reason: "终点不匹配 " + r.ToRef}
		}
	}
	// 时钟域限制
	if r.ClockRef != "" {
		c := m.Graph.NodeClock(toNode)
		if c == nil || c.Name != r.ClockRef {
			return MatchResult{Matched: false, Reason: "终点时钟域不匹配 " + r.ClockRef}
		}
	}
	// 同节点自拼拒绝
	if p.FromNodeID == p.ToNodeID {
		return MatchResult{Matched: false, Reason: "同节点自拼路径"}
	}
	// multicycle：仅放宽，仍视为覆盖
	switch r.Type {
	case model.RuleTypeFalsePath, model.RuleTypeMulticycle, model.RuleTypeMaxDelay:
		return MatchResult{Matched: true, Reason: r.Type + " 覆盖"}
	default:
		return MatchResult{Matched: false, Reason: "未知规则类型"}
	}
}

// refMatches 判断引用（节点名或时钟名）是否与节点匹配。
// 规则引用可能是节点名、时钟名，或 "clock:名称" 形式。
func (m *RuleMatcher) refMatches(ref string, node *model.GraphNode) bool {
	// 精确节点名
	if node.Name == ref {
		return true
	}
	// 前缀 "clock:" 表示节点所属时钟域
	if len(ref) > 6 && ref[:6] == "clock:" {
		clockName := ref[6:]
		c := m.Graph.NodeClock(node)
		return c != nil && c.Name == clockName
	}
	return false
}
