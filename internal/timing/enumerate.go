package timing

import (
	"fmt"

	"task166-timingqa/internal/model"
)

// EnumerateResult 是一次路径枚举的批次结果。
type EnumerateResult struct {
	Paths   []model.Path // 本次新枚举出的路径
	NextPos int          // 下一个起点索引
	Total   int          // 起点总数
	Done    bool         // 是否全部完成
}

// Enumerate 从 startPos 开始枚举起点，每批最多 batch 个起点，
// 每个起点做一次受限 DFS 找到所有寄存器/端口终止路径。
// 返回游标位置，供重启后继续。
func Enumerate(g *Graph, startPos, batch int, maxDepth int) (*EnumerateResult, error) {
	starters := g.Starters()
	if startPos >= len(starters) {
		return &EnumerateResult{NextPos: len(starters), Total: len(starters), Done: true}, nil
	}
	end := startPos + batch
	if end > len(starters) {
		end = len(starters)
	}
	res := &EnumerateResult{Total: len(starters)}
	for i := startPos; i < end; i++ {
		start := starters[i]
		paths := enumerateFrom(g, start, maxDepth)
		res.Paths = append(res.Paths, paths...)
	}
	// 游标前进到本批结束位置，重启后从此处续跑，避免重复枚举已完成起点。
	res.NextPos = end
	res.Done = end >= len(starters)
	return res, nil
}

// enumerateFrom 从单个起点出发枚举所有终止于寄存器/端口的简单路径。
func enumerateFrom(g *Graph, start *model.GraphNode, maxDepth int) []model.Path {
	var out []model.Path
	visited := map[string]bool{start.ID: true}
	var dfs func(cur *model.GraphNode, nodes []string, delay int64)
	dfs = func(cur *model.GraphNode, nodes []string, delay int64) {
		if len(nodes) > maxDepth {
			return
		}
		if len(nodes) > 1 && (cur.Kind == model.NodeReg || cur.Kind == model.NodePort) {
			// 终点：构造路径（起点到终点）
			endNode := cur
			startNode := g.Nodes[nodes[0]]
			if startNode == nil {
				return
			}
			p := model.Path{
				ID:          model.NewID(),
				SnapshotID:  g.SnapshotID,
				FromNodeID:  startNode.ID,
				FromClockID: startNode.ClockID,
				ToNodeID:    endNode.ID,
				ToClockID:   endNode.ClockID,
				CrossClock:  g.IsCrossClock(startNode, endNode),
				Critical:    startNode.Critical || endNode.Critical,
				DelayPS:     delay,
				HopCount:    len(nodes) - 1,
				Status:      model.PathPending,
				Nodes:       append([]string(nil), nodes...),
			}
			out = append(out, p)
			// 若终点是寄存器，不再穿越（寄存器是时序边界）
			if cur.Kind == model.NodeReg {
				return
			}
		}
		for _, e := range g.Adj[cur.ID] {
			next := g.Nodes[e.ToID]
			if next == nil || visited[next.ID] {
				continue
			}
			visited[next.ID] = true
			dfs(next, append(nodes, next.ID), delay+e.DelayPS)
			delete(visited, next.ID)
		}
	}
	dfs(start, []string{start.ID}, 0)
	return out
}

// PathSummary 生成路径的人类可读摘要，用于证明展示。
func PathSummary(g *Graph, p *model.Path) string {
	names := make([]string, 0, len(p.Nodes))
	for _, id := range p.Nodes {
		if n, ok := g.Nodes[id]; ok {
			names = append(names, n.Name)
		} else {
			names = append(names, "?")
		}
	}
	return fmt.Sprintf("%s -> %s (hops=%d delay=%dps)", names[0], names[len(names)-1], p.HopCount, p.DelayPS)
}
