package service

import (
	"testing"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/store"
)

func TestBug06_RevokeRemovesRuleFromReviewFlow(t *testing.T) {
	st, err := store.Open("")
	if err != nil { t.Fatalf("Open() error = %v", err) }
	defer st.Close()
	app := New(st)
	sn := createReviewableSnapshot(t, app, "revoke")
	rule, err := app.Rule.Submit(RuleInput{SnapshotID: sn.ID, Type: model.RuleTypeFalsePath, FromRef: "ra", ToRef: "rb"})
	if err != nil { t.Fatalf("Submit() error = %v", err) }
	if err := app.Rule.PromoteToPending(rule.ID); err != nil { t.Fatalf("PromoteToPending() error = %v", err) }
	if _, err := app.Review.Submit(rule.ID, 2, model.DecisionApproved, "reviewer", "ok"); err != nil { t.Fatalf("Review() error = %v", err) }
	if err := app.Review.Revoke(rule.ID); err != nil { t.Fatalf("Revoke() error = %v", err) }
	got, err := app.Rule.Get(rule.ID)
	if err != nil { t.Fatalf("Get() error = %v", err) }
	if got.Status != "revoked" { t.Fatalf("revoked rule returned to review flow: %+v", got) }
}
