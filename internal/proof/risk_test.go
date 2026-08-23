package proof

import (
	"testing"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/timing"
)

func TestCriticalRulesRecognizesClockDomainWithCriticalRegister(t *testing.T) {
	clock := model.ClockDomain{ID: "clk-1", Name: "core"}
	graph := timing.NewGraph([]model.GraphNode{{ID: "reg-1", Name: "critical_reg", Kind: model.NodeReg, ClockID: clock.ID, Critical: true}}, nil, []model.ClockDomain{clock})
	rules := []model.Rule{{ID: "r1", FromRef: "clock:core", ToRef: "other"}, {ID: "r2", FromRef: "other", ToRef: "other2"}}

	critical := CriticalRules(graph, rules)
	if len(critical) != 1 || critical[0].ID != "r1" {
		t.Fatalf("CriticalRules() = %#v, want only r1", critical)
	}
}
