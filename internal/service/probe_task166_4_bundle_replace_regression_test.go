package service

import (
	"testing"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/store"
)

func TestBug04_ReplaceBundlePreservesRulesWhenOmitted(t *testing.T) {
	st, err := store.Open("")
	if err != nil { t.Fatalf("Open() error = %v", err) }
	defer st.Close()
	app := New(st)
	sn := createReviewableSnapshot(t, app, "bundle")
	rule, err := app.Rule.Submit(RuleInput{SnapshotID: sn.ID, Type: model.RuleTypeFalsePath, FromRef: "ra", ToRef: "rb"})
	if err != nil { t.Fatalf("Submit() error = %v", err) }
	if err := app.Rule.PromoteToPending(rule.ID); err != nil { t.Fatalf("PromoteToPending() error = %v", err) }
	if _, err := app.Review.Submit(rule.ID, 2, model.DecisionApproved, "reviewer", "ok"); err != nil { t.Fatalf("Review() error = %v", err) }
	old, err := app.Bundle.Issue(model.BundleIssue{SnapshotID: sn.ID, Name: "v1", RuleIDs: []string{rule.ID}})
	if err != nil { t.Fatalf("Issue() error = %v", err) }
	replaced, err := app.Bundle.Replace(old.ID, model.BundleIssue{})
	if err != nil { t.Fatalf("Replace() error = %v", err) }
	if len(replaced.RuleIDs) != 1 || replaced.RuleIDs[0] != rule.ID { t.Fatalf("replacement lost rules: %+v", replaced) }
	current, err := app.Bundle.Get(old.ID)
	if err != nil { t.Fatalf("Get(old) error = %v", err) }
	if current.Status != model.BundleSuperseded || current.SupersededBy != replaced.ID { t.Fatalf("old bundle was not superseded: %+v", current) }
}
