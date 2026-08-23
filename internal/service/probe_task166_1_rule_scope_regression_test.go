package service

import (
	"testing"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/store"
)

func TestBug01_RuleTextIsScopedToDesignSnapshot(t *testing.T) {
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
		t.Fatalf("same rule text leaked across snapshots: first=%+v second=%+v", ruleOne, ruleTwo)
	}
}
