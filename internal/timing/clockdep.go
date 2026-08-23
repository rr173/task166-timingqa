package timing

import (
	"fmt"

	"task166-timingqa/internal/model"
)

// ClockDep 时钟域依赖关系（派生时钟的父时钟）。
type ClockDep struct {
	Parent *model.ClockDomain
	Child  *model.ClockDomain
}

// ValidateClockAcyclic 检测时钟域依赖环。
// 若存在环返回 ErrClockCycle。
func ValidateClockAcyclic(clocks []model.ClockDomain) error {
	// 构建邻接：child -> parent
	parentOf := map[string]string{} // child id -> parent id
	for _, c := range clocks {
		if c.Kind == model.ClockDerived && c.ParentID != "" {
			parentOf[c.ID] = c.ParentID
		}
	}
	// 逐个时钟做 DFS 找环
	state := map[string]int{} // 0 未访问 1 访问中 2 已完成
	var visit func(id string) error
	visit = func(id string) error {
		switch state[id] {
		case 1:
			return model.ErrClockCycle
		case 2:
			return nil
		}
		state[id] = 1
		if p, ok := parentOf[id]; ok {
			if err := visit(p); err != nil {
				return fmt.Errorf("时钟环: %w", err)
			}
		}
		state[id] = 2
		return nil
	}
	for _, c := range clocks {
		if err := visit(c.ID); err != nil {
			return err
		}
	}
	return nil
}

// CrossClockPairs 枚举图中所有跨时钟域寄存器对（起点-终点）。
// 返回用于审查页面的时钟域关系展示。
func CrossClockPairs(g *Graph) []string {
	seen := map[string]bool{}
	var out []string
	for _, n := range g.Nodes {
		if n.Kind != model.NodeReg || n.ClockID == "" {
			continue
		}
		for _, e := range g.Adj[n.ID] {
			to := g.Nodes[e.ToID]
			if to == nil || to.Kind != model.NodeReg || to.ClockID == "" {
				continue
			}
			if n.ClockID == to.ClockID {
				continue
			}
			key := n.ClockID + "->" + to.ClockID
			if !seen[key] {
				seen[key] = true
				cf := g.Clocks[n.ClockID]
				ct := g.Clocks[to.ClockID]
				if cf != nil && ct != nil {
					out = append(out, cf.Name+" -> "+ct.Name)
				}
			}
		}
	}
	return out
}
