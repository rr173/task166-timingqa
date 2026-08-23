package service

import (
	"testing"
	"task166-timingqa/internal/model"
	"task166-timingqa/internal/store"
)

func TestBug10_CriticalPathRemainsRiskMasked(t *testing.T) {
	st, err := store.Open("")
	if err != nil { t.Fatalf("Open() error = %v", err) }
	defer st.Close()
	app := New(st)
	sn := createReviewableSnapshot(t, app, "risk")
	if _, err := app.Rule.Submit(RuleInput{SnapshotID: sn.ID, Type: model.RuleTypeFalsePath, FromRef: "ra", ToRef: "rb"}); err != nil { t.Fatalf("Submit() error = %v", err) }
	if _, err := app.Path.Analyze(sn.ID); err != nil { t.Fatalf("Analyze() error = %v", err) }
	paths, err := app.Path.List(sn.ID, "risk_mask", 0)
	if err != nil { t.Fatalf("List() error = %v", err) }
	if len(paths) == 0 { t.Fatal("critical path was not retained as risk_mask") }
}
