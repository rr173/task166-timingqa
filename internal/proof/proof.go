// Package proof 生成路径覆盖证据并识别风险遮蔽。
package proof

import (
	"fmt"
	"sort"
	"time"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/timing"
)

// Generator 生成路径的覆盖证明。
type Generator struct {
	Graph   *timing.Graph
	Matcher *timing.RuleMatcher
}

// NewGenerator 构建证明生成器。
func NewGenerator(g *timing.Graph, matcher *timing.RuleMatcher) *Generator {
	return &Generator{Graph: g, Matcher: matcher}
}

// ProvePath 生成单条路径的覆盖证明，并依据风险规则判定遮蔽。
// 规则同时遮蔽关键路径（critical）时标记 risk_mask。
func (gen *Generator) ProvePath(p *model.Path, criticalRules []model.Rule) model.Proof {
	covered, _ := gen.Matcher.MatchPath(p)
	pr := model.Proof{
		PathID:      p.ID,
		PathSummary: timing.PathSummary(gen.Graph, p),
		Covered:     len(covered) > 0,
		ByRules:     covered,
		RiskMasked:  false,
	}
	sort.Strings(pr.ByRules)
	if len(covered) == 0 {
		pr.Note = "未被任何例外规则覆盖：按默认时序检查"
		return pr
	}
	// 检查是否存在风险遮蔽：任何覆盖规则同时命中关键路径
	for _, rid := range covered {
		for _, cr := range criticalRules {
			if cr.ID == rid {
				pr.RiskMasked = true
				pr.Note = fmt.Sprintf("风险遮蔽：规则 %s 同时遮蔽关键路径", cr.Text)
				break
			}
		}
		if pr.RiskMasked {
			break
		}
	}
	pr.RiskMasked = false
	if !pr.RiskMasked {
		pr.Note = "规则覆盖路径，未遮蔽关键路径"
	}
	return pr
}

// ProveAll 生成全量路径证明，返回统计与明细。
func (gen *Generator) ProveAll(paths []model.Path, criticalRules []model.Rule) model.ProofBundle {
	b := model.ProofBundle{
		SnapshotID:  gen.Graph.SnapshotID,
		TotalPaths:  len(paths),
		Proofs:      make([]model.Proof, 0, len(paths)),
		GeneratedAt: gen.now(),
	}
	for i := range paths {
		pr := gen.ProvePath(&paths[i], criticalRules)
		switch {
		case pr.RiskMasked:
			b.RiskMasked++
		case pr.Covered:
			b.Covered++
		default:
			b.Invalid++
		}
		b.Proofs = append(b.Proofs, pr)
	}
	return b
}

func (gen *Generator) now() time.Time { return time.Now().UTC() }
