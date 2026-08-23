package parser

import "testing"

func TestParseBuildsUsableDesign(t *testing.T) {
	design, err := Parse("clock core 100 0\nreg src core\ncomb mux\nreg dst core critical\nedge src mux 10\nedge mux dst 20\n")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(design.Clocks) != 1 || len(design.Nodes) != 3 || len(design.Edges) != 2 {
		t.Fatalf("unexpected design sizes: clocks=%d nodes=%d edges=%d", len(design.Clocks), len(design.Nodes), len(design.Edges))
	}
	if design.Nodes[0].ClockID == "core" {
		t.Fatal("register clock name was not resolved to its stored ID")
	}
}

func TestParseRejectsUnknownEdgeEndpoint(t *testing.T) {
	_, err := Parse("clock core 100\nreg src core\nedge src absent 10\n")
	if err == nil {
		t.Fatal("Parse() accepted an edge to an unknown node")
	}
}
