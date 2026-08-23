package timing

import (
	"testing"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/parser"
)

func TestRuleMatchSample(t *testing.T) {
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
	nameToID := make(map[string]string, len(d.Nodes))
	for i := range d.Nodes {
		nameToID[d.Nodes[i].Name] = d.Nodes[i].ID
	}
	for i := range d.Edges {
		d.Edges[i].FromID = nameToID[d.Edges[i].FromID]
		d.Edges[i].ToID = nameToID[d.Edges[i].ToID]
	}
	g := NewGraph(d.Nodes, d.Edges, d.Clocks)
	res, err := Enumerate(g, 0, 100, 64)
	if err != nil {
		t.Fatalf("enum: %v", err)
	}
	t.Logf("paths=%d", len(res.Paths))
	r2 := model.Rule{
		Type:    model.RuleTypeFalsePath,
		FromRef: "clock:clk_a",
		ToRef:   "clock:clk_b",
	}
	m := NewRuleMatcher(g, []model.Rule{r2})
	for _, p := range res.Paths {
		covered, _ := m.MatchPath(&p)
		from := g.Nodes[p.FromNodeID]
		to := g.Nodes[p.ToNodeID]
		t.Logf("path %s->%s cross=%v critical=%v covered=%v", from.Name, to.Name, p.CrossClock, p.Critical, len(covered))
	}
}
