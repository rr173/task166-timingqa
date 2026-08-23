package proof

import (
	"task166-timingqa/internal/model"
	"task166-timingqa/internal/timing"
)

// CriticalRules 从规则集合中选出可能影响关键路径的规则。
// 关键路径判定：规则引用到的端点或时钟域内存在 critical 节点。
func CriticalRules(g *timing.Graph, rules []model.Rule) []model.Rule {
	var out []model.Rule
	for _, r := range rules {
		if ruleTouchesCritical(g, r) {
			out = append(out, r)
		}
	}
	return out
}

// ruleTouchesCritical 判断规则是否触及关键节点。
// 支持引用：节点名、时钟域名、clock:时钟域名。
func ruleTouchesCritical(g *timing.Graph, r model.Rule) bool {
	if refTouchesCritical(g, r.FromRef) {
		return true
	}
	if refTouchesCritical(g, r.ToRef) {
		return true
	}
	if r.ClockRef != "" {
		if c, ok := g.ClockByName[r.ClockRef]; ok && clockDomainHasCritical(g, c) {
			return true
		}
	}
	return false
}

// refTouchesCritical 判断单个引用是否触及关键节点。
func refTouchesCritical(g *timing.Graph, ref string) bool {
	if ref == "" || ref == "*" {
		return false
	}
	if len(ref) > 6 && ref[:6] == "clock:" {
		clockName := ref[6:]
		if c, ok := g.ClockByName[clockName]; ok {
			return clockDomainHasCritical(g, c)
		}
		return false
	}
	if node, ok := g.ByName[ref]; ok {
		return node.Critical
	}
	if c, ok := g.ClockByName[ref]; ok {
		return clockDomainHasCritical(g, c)
	}
	return false
}

// clockDomainHasCritical 判断时钟域下是否存在关键节点。
func clockDomainHasCritical(g *timing.Graph, clock *model.ClockDomain) bool {
	if clock == nil {
		return false
	}
	for _, n := range g.Nodes {
		if n.ClockID == clock.ID && n.Critical {
			return true
		}
	}
	return false
}
