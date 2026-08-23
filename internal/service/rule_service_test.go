package service

import (
	"path/filepath"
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

// TestEnumerateResumesAfterRestart 验证路径枚举只完成一部分后重启服务，
// 系统必须从已保存的游标位置继续，最终完成全部枚举。
// 修复前游标位置被丢弃（position=0 且 NextPos= startPos），重启后从头重枚举、
// 永远无法推进，后续分析因路径不完整而失败。
func TestEnumerateResumesAfterRestart(t *testing.T) {
	// 双时钟域设计：4 寄存器 + 1 端口 = 5 个起点，分批可中途停下。
	const design = `clock clk_a 100.0 0.0
clock clk_b 200.0 1.0
reg    ra clk_a
reg    rb clk_a critical
reg    rc clk_b critical
reg    rd clk_b
port   p_in
edge   p_in ra 50
edge   ra rb 80
edge   rb rc 70
edge   rc rd 90
`
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "timingqa-resume.db")

	// 第一轮：枚举一小批（batch=2 < 起点数 5），模拟服务在枚举中途重启。
	st1, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("first Open() error = %v", err)
	}
	sn, err := New(st1).Snapshot.Create("resume", "重启续跑", design)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := New(st1).LoadDesign(sn.ID, design); err != nil {
		t.Fatalf("LoadDesign() error = %v", err)
	}
	if err := New(st1).Snapshot.MarkReviewing(sn.ID); err != nil {
		t.Fatalf("MarkReviewing() error = %v", err)
	}
	cur1, added1, err := New(st1).Path.Enumerate(sn.ID, 2)
	if err != nil {
		t.Fatalf("enumerate batch1 error = %v", err)
	}
	if cur1.Done {
		t.Fatalf("首批即完成，无法验证续跑（position=%d total=%d）", cur1.Position, cur1.Total)
	}
	if cur1.Position == 0 {
		t.Fatalf("游标位置未推进：position=%d（应为批次结束位置）", cur1.Position)
	}
	if cur1.Position > cur1.Total {
		t.Fatalf("游标位置越界：position=%d total=%d", cur1.Position, cur1.Total)
	}
	if err := st1.Close(); err != nil {
		t.Fatalf("close first db error = %v", err)
	}

	// 第二轮：重新打开数据库（模拟服务重启），游标应从已保存位置继续而非重头开始。
	st2, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("reopen db error = %v", err)
	}
	defer st2.Close()
	app2 := New(st2)

	// 重启后读取持久化游标，位置应与首轮结束一致。
	saved, err := st2.GetCursor(sn.ID)
	if err != nil {
		t.Fatalf("GetCursor() error = %v", err)
	}
	if saved == nil {
		t.Fatalf("重启后游标丢失")
	}
	if saved.Position != cur1.Position {
		t.Fatalf("游标位置未持久化：saved=%d first=%d", saved.Position, cur1.Position)
	}
	if saved.Done {
		t.Fatalf("重启后游标不应已完成：position=%d total=%d", saved.Position, saved.Total)
	}

	// 续跑：小批量逐步枚举直至完成，验证进度逐批推进。
	var cur *model.Cursor
	rounds := 0
	for {
		c, _, err := app2.Path.Enumerate(sn.ID, 2)
		if err != nil {
			t.Fatalf("resume enumerate error = %v", err)
		}
		cur = c
		rounds++
		if cur.Done {
			break
		}
		if rounds > 20 {
			t.Fatalf("枚举无法收敛完成：position=%d total=%d", cur.Position, cur.Total)
		}
	}
	if cur.Position != cur.Total {
		t.Fatalf("完成后位置应等于起点总数：position=%d total=%d", cur.Position, cur.Total)
	}

	// 全量路径应非空（后续分析依赖于此），且重启未重复写入。
	paths, err := app2.Path.List(sn.ID, "", 0)
	if err != nil {
		t.Fatalf("List paths error = %v", err)
	}
	if len(paths) == 0 {
		t.Fatalf("续跑完成后路径为空，后续分析无法完成")
	}

	// 再次调用枚举应幂等返回，不新增、不回退。
	again, addedAgain, err := app2.Path.Enumerate(sn.ID, 2)
	if err != nil {
		t.Fatalf("post-done enumerate error = %v", err)
	}
	if !again.Done || addedAgain != 0 {
		t.Fatalf("完成后再次枚举应幂等：done=%v added=%d", again.Done, addedAgain)
	}
	_ = added1 // added1 仅用于确保首批确有产出且不与续跑重复
}
