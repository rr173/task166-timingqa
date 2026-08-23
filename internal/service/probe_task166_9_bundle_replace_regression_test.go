package service

import (
	"testing"
	"task166-timingqa/internal/model"
	"task166-timingqa/internal/store"
)

func TestBug09_ReplacementSupersedesPriorBundle(t *testing.T) {
	st, err := store.Open("")
	if err != nil { t.Fatalf("Open() error = %v", err) }
	defer st.Close()
	app := New(st)
	sn := createReviewableSnapshot(t, app, "replace")
	rule, err := app.Rule.Submit(RuleInput{SnapshotID: sn.ID, Type: model.RuleTypeFalsePath, FromRef: "ra", ToRef: "rb"})
	if err != nil { t.Fatalf("Submit() error = %v", err) }
	if err := app.Rule.PromoteToPending(rule.ID); err != nil { t.Fatalf("PromoteToPending() error = %v", err) }
	if _, err := app.Review.Submit(rule.ID, 2, model.DecisionApproved, "reviewer", "ok"); err != nil { t.Fatalf("Review() error = %v", err) }
	old, err := app.Bundle.Issue(model.BundleIssue{SnapshotID: sn.ID, Name: "v1", RuleIDs: []string{rule.ID}})
	if err != nil { t.Fatalf("Issue() error = %v", err) }
	newer, err := app.Bundle.Replace(old.ID, model.BundleIssue{})
	if err != nil { t.Fatalf("Replace() error = %v", err) }
	if newer.Name != "v1-rev2" { t.Fatalf("replacement name = %q", newer.Name) }
	stored, err := app.Bundle.Get(old.ID)
	if err != nil { t.Fatalf("Get() error = %v", err) }
	if stored.Status != "superseded" || stored.SupersededBy != newer.ID { t.Fatalf("old bundle was not superseded: %+v", stored) }
}
