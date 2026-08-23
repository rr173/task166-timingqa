// Package timing 实现时序路径枚举与例外规则匹配。
package timing

import (
	"sort"

	"task166-timingqa/internal/model"
)

// Graph 是内存中的时序图视图，供路径枚举使用。
type Graph struct {
	SnapshotID string
	Nodes      map[string]*model.GraphNode // id -> node
	ByName     map[string]*model.GraphNode // name -> node
	Clocks     map[string]*model.ClockDomain
	ClockByName map[string]*model.ClockDomain
	Adj        map[string][]*model.Edge // from node id -> edges
}

// NewGraph 由存储数据构建内存图。
func NewGraph(nodes []model.GraphNode, edges []model.Edge, clocks []model.ClockDomain) *Graph {
	g := &Graph{
		Nodes:       map[string]*model.GraphNode{},
		ByName:      map[string]*model.GraphNode{},
		Clocks:      map[string]*model.ClockDomain{},
		ClockByName: map[string]*model.ClockDomain{},
		Adj:         map[string][]*model.Edge{},
	}
	for i := range nodes {
		n := &nodes[i]
		g.Nodes[n.ID] = n
		g.ByName[n.Name] = n
	}
	for i := range clocks {
		c := &clocks[i]
		g.Clocks[c.ID] = c
		g.ClockByName[c.Name] = c
	}
	for i := range edges {
		e := &edges[i]
		g.Adj[e.FromID] = append(g.Adj[e.FromID], e)
	}
	return g
}

// Starters 返回路径枚举的起点节点（寄存器或端口）。
func (g *Graph) Starters() []*model.GraphNode {
	var out []*model.GraphNode
	for _, n := range g.Nodes {
		if n.Kind == model.NodeReg || n.Kind == model.NodePort {
			out = append(out, n)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// StartersByClock 返回指定时钟域下的起点寄存器。
func (g *Graph) StartersByClock(clockName string) []*model.GraphNode {
	clock, ok := g.ClockByName[clockName]
	if !ok {
		return nil
	}
	var out []*model.GraphNode
	for _, n := range g.Nodes {
		if n.Kind == model.NodeReg && n.ClockID == clock.ID {
			out = append(out, n)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// IsCrossClock 判断路径是否跨越不同时钟域。
func (g *Graph) IsCrossClock(from, to *model.GraphNode) bool {
	if from == nil || to == nil {
		return false
	}
	if from.Kind != model.NodeReg || to.Kind != model.NodeReg {
		return false
	}
	return from.ClockID != to.ClockID
}

// ResolveRef 解析规则中的端点引用：优先节点名，其次时钟域名。
// 返回节点（可能 nil）与时钟域（可能 nil），同时报告是否命中时钟域。
func (g *Graph) ResolveRef(ref string) (node *model.GraphNode, clock *model.ClockDomain, isClock bool) {
	if n, ok := g.ByName[ref]; ok {
		return n, nil, false
	}
	if c, ok := g.ClockByName[ref]; ok {
		return nil, c, true
	}
	return nil, nil, false
}

// NodeClock 返回节点所属时钟域（端口节点无时钟，返回 nil）。
func (g *Graph) NodeClock(n *model.GraphNode) *model.ClockDomain {
	if n == nil || n.ClockID == "" {
		return nil
	}
	if c, ok := g.Clocks[n.ClockID]; ok {
		return c
	}
	return nil
}
