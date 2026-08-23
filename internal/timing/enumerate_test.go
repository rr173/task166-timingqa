package timing

import (
	"testing"

	"task166-timingqa/internal/parser"
)

func TestEnumerateSample(t *testing.T) {
	text := `clock clk_a 100.0 0.0
clock clk_b 200.0 1.0
reg    ra clk_a
reg    rb clk_a critical
reg    rc clk_b critical
reg    rd clk_b
comb   c1
comb   c2
port   p_in
edge   p_in ra 50
edge   ra c1 80
edge   c1 rb 60
edge   rb c2 70
edge   c2 rc 90
edge   rc rd 40
`
	d, err := parser.Parse(text)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	// 边引用名称，解析为节点 ID（与 service.LoadDesign 一致）
	nameToID := make(map[string]string, len(d.Nodes))
	for i := range d.Nodes {
		nameToID[d.Nodes[i].Name] = d.Nodes[i].ID
	}
	for i := range d.Edges {
		d.Edges[i].FromID = nameToID[d.Edges[i].FromID]
		d.Edges[i].ToID = nameToID[d.Edges[i].ToID]
	}
	g := NewGraph(d.Nodes, d.Edges, d.Clocks)
	g.SnapshotID = "x"
	res, err := Enumerate(g, 0, 100, 64)
	if err != nil {
		t.Fatalf("enumerate: %v", err)
	}
	if !res.Done {
		t.Fatalf("not done: next=%d total=%d", res.NextPos, res.Total)
	}
	if len(res.Paths) == 0 {
		t.Fatalf("no paths")
	}
	t.Logf("paths=%d", len(res.Paths))
	for _, p := range res.Paths {
		t.Logf("  %s -> %s hops=%d delay=%d cross=%v crit=%v", p.FromNodeID, p.ToNodeID, p.HopCount, p.DelayPS, p.CrossClock, p.Critical)
	}
}
