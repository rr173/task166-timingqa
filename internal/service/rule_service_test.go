package service

import (
	"errors"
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

func TestSubmitSameRuleTextIsIdempotentWithinSnapshot(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer st.Close()
	app := New(st)
	snapshot := createReviewableSnapshot(t, app, "review")

	input := RuleInput{SnapshotID: snapshot.ID, Type: model.RuleTypeFalsePath, FromRef: "ra", ToRef: "rb"}
	ruleOne, err := app.Rule.Submit(input)
	if err != nil {
		t.Fatalf("first Submit() error = %v", err)
	}
	ruleTwo, err := app.Rule.Submit(input)
	if err != nil {
		t.Fatalf("second Submit() error = %v", err)
	}
	if ruleOne.ID != ruleTwo.ID || ruleTwo.SnapshotID != snapshot.ID {
		t.Fatalf("same snapshot rule submission was not idempotent: first=%+v second=%+v", ruleOne, ruleTwo)
	}
}

// TestStaleReviewDoesNotOverrideExistingDecision 验证：同一条规则已被审查者批准后，
// 另一位审查者带着过期版本再次提交决定，接口必须明确返回 ErrConflict，
// 且陈旧审查不得覆盖已有结论（历史决定保持不变）。
func TestStaleReviewDoesNotOverrideExistingDecision(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer st.Close()
	app := New(st)
	snapshot := createReviewableSnapshot(t, app, "stale")

	rule, err := app.Rule.Submit(RuleInput{
		SnapshotID: snapshot.ID,
		Type:       model.RuleTypeFalsePath,
		FromRef:    "ra",
		ToRef:      "rb",
	})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	if err := app.Rule.PromoteToPending(rule.ID); err != nil {
		t.Fatalf("PromoteToPending() error = %v", err)
	}
	// 提审后规则版本递增，重新读取以获得当前版本。
	rule, err = app.Rule.Get(rule.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	currentVer := rule.Version

	// 审查者 A 基于当前版本批准，规则版本随之递增。
	approved, err := app.Review.Submit(rule.ID, currentVer, model.DecisionApproved, "alice", "同意")
	if err != nil {
		t.Fatalf("first Review.Submit() error = %v", err)
	}
	if approved.Status != model.DecisionApproved {
		t.Fatalf("决定未批准: %+v", approved)
	}

	// 审查者 B 带着过期版本（currentVer - 1）再次提交，应被明确拒绝为冲突。
	staleVer := currentVer - 1
	_, err = app.Review.Submit(rule.ID, staleVer, model.DecisionRework, "bob", "过期版本")
	if !errors.Is(err, model.ErrConflict) {
		t.Fatalf("期望 ErrConflict，得到 %v", err)
	}
	// 冲突上下文应携带已有最新决定与版本差异。
	var ce *model.ConflictError
	if !errors.As(err, &ce) {
		t.Fatalf("期望 *ConflictError，得到 %T", err)
	}
	if ce.Detail.RuleID != rule.ID ||
		ce.Detail.ExpectedVersion != staleVer ||
		ce.Detail.ExpectedVersion == ce.Detail.CurrentVersion {
		t.Fatalf("冲突上下文不匹配: %+v", ce.Detail)
	}
	if ce.Detail.Latest == nil ||
		ce.Detail.Latest.Status != model.DecisionApproved ||
		ce.Detail.Latest.Reviewer != "alice" {
		t.Fatalf("冲突上下文未携带已有最新决定: %+v", ce.Detail.Latest)
	}

	// 陈旧审查不得覆盖已有结论：历史中仍只有 A 的一条批准决定。
	hist, err := app.Review.History(rule.ID)
	if err != nil {
		t.Fatalf("History() error = %v", err)
	}
	if len(hist) != 1 ||
		hist[0].Status != model.DecisionApproved ||
		hist[0].Reviewer != "alice" {
		t.Fatalf("陈旧审查覆盖了已有结论: %+v", hist)
	}
	// 规则状态仍为已接受，未被陈旧 rework 回退为草稿。
	cur, err := app.Rule.Get(rule.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if cur.Status != model.RuleAccepted {
		t.Fatalf("陈旧审查改动了规则状态: %s", cur.Status)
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