package service

import (
	"testing"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/store"
)

const isolatedRuleDesign = `clock clk_a 100 0
clock clk_b 200 0
reg ra clk_a
comb c1
reg rb clk_b critical
edge ra c1 80
edge c1 rb 100`

func TestSubmitSameRuleTextIsScopedToSnapshot(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer st.Close()
	app := New(st)
	first := createReviewableSnapshot(t, app, "first")
	second := createReviewableSnapshot(t, app, "second")

	input := RuleInput{Type: model.RuleTypeFalsePath, FromRef: "ra", ToRef: "rb"}
	input.SnapshotID = first.ID
	ruleOne, err := app.Rule.Submit(input)
	if err != nil {
		t.Fatalf("first Submit() error = %v", err)
	}
	input.SnapshotID = second.ID
	ruleTwo, err := app.Rule.Submit(input)
	if err != nil {
		t.Fatalf("second Submit() error = %v", err)
	}
	if ruleOne.ID == ruleTwo.ID || ruleTwo.SnapshotID != second.ID {
		t.Fatalf("rules were incorrectly shared across snapshots: first=%+v second=%+v", ruleOne, ruleTwo)
	}
}

func createReviewableSnapshot(t *testing.T, app *App, name string) *model.Snapshot {
	t.Helper()
	sn, err := app.Snapshot.Create(name, "test", isolatedRuleDesign)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := app.LoadDesign(sn.ID, isolatedRuleDesign); err != nil {
		t.Fatalf("LoadDesign() error = %v", err)
	}
	if err := app.Snapshot.MarkReviewing(sn.ID); err != nil {
		t.Fatalf("MarkReviewing() error = %v", err)
	}
	if _, _, err := app.Path.Enumerate(sn.ID, 100); err != nil {
		t.Fatalf("Enumerate() error = %v", err)
	}
	return sn
}
