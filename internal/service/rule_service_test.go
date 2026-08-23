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

// TestSubmitSameRuleTextAcrossSnapshotsMustNotReuse 断言：两份不同设计快照提交文字
// 相同的时序例外规则时，第二条必须各自落库，不得复用第一份快照的规则记录。
func TestSubmitSameRuleTextAcrossSnapshotsMustNotReuse(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer st.Close()
	app := New(st)

	snapA := createReviewableSnapshot(t, app, "snapA")
	snapB := createReviewableSnapshot(t, app, "snapB")

	inputA := RuleInput{SnapshotID: snapA.ID, Type: model.RuleTypeFalsePath, FromRef: "ra", ToRef: "rb"}
	ruleA, err := app.Rule.Submit(inputA)
	if err != nil {
		t.Fatalf("Submit snapA() error = %v", err)
	}
	// 第二份快照提交完全相同的规则文本
	inputB := RuleInput{SnapshotID: snapB.ID, Type: model.RuleTypeFalsePath, FromRef: "ra", ToRef: "rb"}
	ruleB, err := app.Rule.Submit(inputB)
	if err != nil {
		t.Fatalf("Submit snapB() error = %v", err)
	}
	if ruleA.ID == ruleB.ID {
		t.Fatalf("第二份快照复用了第一份快照的规则记录: ruleA.ID=ruleB.ID=%s", ruleA.ID)
	}
	if ruleA.SnapshotID != snapA.ID || ruleB.SnapshotID != snapB.ID {
		t.Fatalf("规则归属错误: ruleA.snap=%s want=%s, ruleB.snap=%s want=%s",
			ruleA.SnapshotID, snapA.ID, ruleB.SnapshotID, snapB.ID)
	}
	// 各自快照列表中只能看到自己的规则
	rulesA, err := app.Rule.List(snapA.ID)
	if err != nil {
		t.Fatalf("List snapA() error = %v", err)
	}
	rulesB, err := app.Rule.List(snapB.ID)
	if err != nil {
		t.Fatalf("List snapB() error = %v", err)
	}
	if len(rulesA) != 1 || rulesA[0].ID != ruleA.ID {
		t.Fatalf("快照A规则列表异常: %+v", rulesA)
	}
	if len(rulesB) != 1 || rulesB[0].ID != ruleB.ID {
		t.Fatalf("快照B规则列表异常: %+v", rulesB)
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
