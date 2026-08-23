package service

import (
	"testing"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/store"
)

// TestReplaceBundleOmittingRulesKeepsOriginalRules 验证：
// 替换已签发约束包时，若新请求省略规则列表（RuleIDs 为空），
// 新包应保留旧包中已审核通过的规则集合，而非丢失。
func TestReplaceBundleOmittingRulesKeepsOriginalRules(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer st.Close()
	app := New(st)
	sn := createReviewableSnapshot(t, app, "replace-bundle")

	// 提交一条例外规则并批准，使其进入 accepted 状态。
	r1, err := app.Rule.Submit(RuleInput{
		SnapshotID: sn.ID,
		Type:       model.RuleTypeFalsePath,
		FromRef:    "ra",
		ToRef:      "rb",
		Reason:     "审查后纳入约束包",
	})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	if err := app.Rule.PromoteToPending(r1.ID); err != nil {
		t.Fatalf("PromoteToPending() error = %v", err)
	}
	// PromoteToPending 递增规则版本，审查须以最新版本号提交。
	current, err := app.Rule.Get(r1.ID)
	if err != nil {
		t.Fatalf("Get rule after promote: %v", err)
	}
	if _, err := app.Review.Submit(r1.ID, current.Version, model.DecisionApproved, "alice", "同意"); err != nil {
		t.Fatalf("Review.Submit() error = %v", err)
	}

	// 签发约束包，包含已接受的规则。
	old, err := app.Bundle.Issue(model.BundleIssue{
		SnapshotID: sn.ID,
		Name:       "constraint-v1",
		RuleIDs:    []string{r1.ID},
	})
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if old.Status != model.BundleIssued {
		t.Fatalf("old bundle status = %s, want issued", old.Status)
	}
	if len(old.RuleIDs) != 1 || old.RuleIDs[0] != r1.ID {
		t.Fatalf("old bundle rules = %v, want [%s]", old.RuleIDs, r1.ID)
	}

	// 替换旧包，但新请求省略规则列表 —— 应沿用旧包规则而非丢失。
	replaced, err := app.Bundle.Replace(old.ID, model.BundleIssue{
		SnapshotID: sn.ID,
		// RuleIDs 故意省略
		Name: "constraint-v2",
	})
	if err != nil {
		t.Fatalf("Replace() error = %v", err)
	}
	if replaced.Status != model.BundleIssued {
		t.Fatalf("replaced bundle status = %s, want issued", replaced.Status)
	}
	if len(replaced.RuleIDs) != 1 || replaced.RuleIDs[0] != r1.ID {
		t.Fatalf("replaced bundle lost original rules: rules = %v, want [%s]",
			replaced.RuleIDs, r1.ID)
	}

	// 旧包应被标记为已替代。
	stale, err := app.Bundle.Get(old.ID)
	if err != nil {
		t.Fatalf("Get(old) error = %v", err)
	}
	if stale.Status != model.BundleSuperseded {
		t.Fatalf("old bundle status = %s, want superseded", stale.Status)
	}
	if stale.SupersededBy != replaced.ID {
		t.Fatalf("old bundle superseded_by = %s, want %s", stale.SupersededBy, replaced.ID)
	}
}
