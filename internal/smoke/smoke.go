// Package smoke 提供 --smoke-test 离线自检：真实创建设计、枚举路径、
// 提交规则、生成证明、审查、签发约束包，并验证重启恢复。
package smoke

import (
	"errors"
	"fmt"
	"os"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/service"
	"task166-timingqa/internal/store"
)

// Run 执行完整的离线自检流程，全部通过返回 nil。
// dbPath 为空时使用临时文件，结束后清理。
func Run(dbPath string) error {
	if dbPath == "" {
		f, err := os.CreateTemp("", "timingqa-smoke-*.db")
		if err != nil {
			return fmt.Errorf("create temp db: %w", err)
		}
		dbPath = f.Name()
		f.Close()
		defer os.Remove(dbPath)
	}
	// 第一轮：建库 + 全流程
	if err := roundOne(dbPath); err != nil {
		return err
	}
	// 第二轮：关闭重开，验证持久化与重启恢复
	if err := roundTwo(dbPath); err != nil {
		return err
	}
	return nil
}

// 设计样例：两个时钟域，若干寄存器与组合逻辑。
const sampleDesign = `# 示例设计：双时钟域数据通路
clock clk_a 100.0 0.0
clock clk_b 200.0 1.0
reg    ra clk_a
reg    rb clk_a critical
reg    rc clk_b critical
reg    rd clk_b
comb   c1
comb   c2
port   p_in
edge   p_in ra 50
edge   ra c1 80
edge   c1 rb 60
edge   rb c2 70
edge   c2 rc 90
edge   rc rd 40
`

func roundOne(dbPath string) error {
	st, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer st.Close()
	app := service.New(st)

	// 1. 创建设计快照
	sn, err := app.Snapshot.Create("design-a", "smoke 测试快照", sampleDesign)
	if err != nil {
		return fmt.Errorf("create snapshot: %w", err)
	}
	// 2. 载入设计
	if _, err := app.LoadDesign(sn.ID, sampleDesign); err != nil {
		return fmt.Errorf("load design: %w", err)
	}
	// 3. 置为可审查
	if err := app.Snapshot.MarkReviewing(sn.ID); err != nil {
		return fmt.Errorf("mark reviewing: %w", err)
	}
	// 4. 枚举路径（分两批模拟游标续跑）
	cur1, added1, err := app.Path.Enumerate(sn.ID, 2)
	if err != nil {
		return fmt.Errorf("enumerate batch1: %w", err)
	}
	cur2, added2, err := app.Path.Enumerate(sn.ID, 100)
	if err != nil {
		return fmt.Errorf("enumerate batch2: %w", err)
	}
	if !cur1.Done && !cur2.Done {
		return fmt.Errorf("枚举未完成")
	}
	if added1+added2 == 0 {
		return fmt.Errorf("枚举未产出路径")
	}
	// 5. 提交例外规则：false_path 窄规则（仅覆盖非关键输入路径 p_in->ra）
	r1, err := app.Rule.Submit(service.RuleInput{
		SnapshotID: sn.ID,
		Type:       model.RuleTypeFalsePath,
		FromRef:    "p_in",
		ToRef:      "ra",
		Reason:     "输入端口到寄存器非关键路径放宽",
	})
	if err != nil {
		return fmt.Errorf("submit rule1: %w", err)
	}
	// 6. 提交关键路径遮蔽规则（应被证明为风险遮蔽）
	_, err = app.Rule.Submit(service.RuleInput{
		SnapshotID: sn.ID,
		Type:       model.RuleTypeFalsePath,
		FromRef:    "clock:clk_a",
		ToRef:      "clock:clk_b",
		Reason:     "宽泛规则，遮蔽关键路径",
	})
	if err != nil {
		return fmt.Errorf("submit rule2: %w", err)
	}
	// 7. 置为待审并审查
	if err := app.Rule.PromoteToPending(r1.ID); err != nil {
		return fmt.Errorf("promote rule1: %w", err)
	}
	d1, err := app.Review.Submit(r1.ID, 2, model.DecisionApproved, "alice", "同意")
	if err != nil {
		return fmt.Errorf("review rule1: %w", err)
	}
	if d1.Status != model.DecisionApproved {
		return fmt.Errorf("决定未批准")
	}
	// 8. 版本冲突：旧版本号提交应被拒绝，且接口明确返回冲突（陈旧审查不覆盖已有结论）
	_, err = app.Review.Submit(r1.ID, 1, model.DecisionRework, "bob", "过期版本")
	if !errors.Is(err, model.ErrConflict) {
		return fmt.Errorf("期望版本冲突 (ErrConflict)，得到 %v", err)
	}
	// 冲突响应应携带已有最新决定，且不覆盖 alice 的批准
	hist, err := app.Review.History(r1.ID)
	if err != nil {
		return fmt.Errorf("history: %w", err)
	}
	if len(hist) != 1 || hist[0].Status != model.DecisionApproved || hist[0].Reviewer != "alice" {
		return fmt.Errorf("陈旧审查覆盖了已有结论: %+v", hist)
	}
	// 9. 分析路径证明
	bundle, err := app.Path.Analyze(sn.ID)
	if err != nil {
		return fmt.Errorf("analyze: %w", err)
	}
	if bundle.RiskMasked == 0 {
		return fmt.Errorf("期望至少一条风险遮蔽路径")
	}
	// 10. 签发约束包（仅含已接受规则 r1）
	cb, err := app.Bundle.Issue(model.BundleIssue{
		SnapshotID: sn.ID,
		Name:       "constraint-v1",
		RuleIDs:    []string{r1.ID},
	})
	if err != nil {
		return fmt.Errorf("issue bundle: %w", err)
	}
	if cb.Status != model.BundleIssued {
		return fmt.Errorf("约束包未签发")
	}
	// 11. 已签发包不可修改：重复签发同 ID 应失败
	if err := st.UpdateBundleIssued(cb.ID); err == nil {
		return fmt.Errorf("已签发约束包可重复签发")
	}
	// 12. 重复规则幂等：相同文本返回既有规则
	r1dup, err := app.Rule.Submit(service.RuleInput{
		SnapshotID: sn.ID,
		Type:       model.RuleTypeFalsePath,
		FromRef:    "p_in",
		ToRef:      "ra",
		Reason:     "重复提交",
	})
	if err != nil {
		return fmt.Errorf("submit dup: %w", err)
	}
	if r1dup.ID != r1.ID {
		return fmt.Errorf("幂等失败：重复提交未返回既有规则")
	}
	// 13. 冻结快照
	if err := app.Snapshot.Freeze(sn.ID); err != nil {
		return fmt.Errorf("freeze: %w", err)
	}
	fmt.Printf("round1 ok: snapshot=%s paths=%d risk_masked=%d bundle=%s\n",
		sn.ID, bundle.TotalPaths, bundle.RiskMasked, cb.ID)
	return nil
}

func roundTwo(dbPath string) error {
	st, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("reopen db: %w", err)
	}
	defer st.Close()
	app := service.New(st)

	// 1. 快照持久化
	snaps, err := app.Snapshot.List()
	if err != nil {
		return fmt.Errorf("list snapshots: %w", err)
	}
	if len(snaps) != 1 {
		return fmt.Errorf("重启后快照数异常: %d", len(snaps))
	}
	sn := snaps[0]
	if sn.Status != model.SnapshotFrozen {
		return fmt.Errorf("快照状态未恢复: %s", sn.Status)
	}
	// 2. 规则持久化
	rules, err := app.Rule.List(sn.ID)
	if err != nil {
		return fmt.Errorf("list rules: %w", err)
	}
	if len(rules) < 2 {
		return fmt.Errorf("重启后规则数异常: %d", len(rules))
	}
	// 3. 路径与游标恢复：游标应 done，不重复写入
	cur, err := st.GetCursor(sn.ID)
	if err != nil {
		return fmt.Errorf("get cursor: %w", err)
	}
	if cur == nil || !cur.Done {
		return fmt.Errorf("游标未恢复为完成")
	}
	_, added, err := app.Path.Enumerate(sn.ID, 100)
	if err != nil {
		return fmt.Errorf("恢复枚举: %w", err)
	}
	if added != 0 {
		return fmt.Errorf("重启后重复写入路径: %d", added)
	}
	// 4. 约束包持久化且不可修改
	bs, err := app.Bundle.List()
	if err != nil {
		return fmt.Errorf("list bundles: %w", err)
	}
	if len(bs) != 1 || bs[0].Status != model.BundleIssued {
		return fmt.Errorf("约束包未恢复: %d/%s", len(bs), firstStatus(bs))
	}
	fmt.Printf("round2 ok: snapshots=%d rules=%d paths_cursor_done=%v bundles=%d\n",
		len(snaps), len(rules), cur.Done, len(bs))
	return nil
}

func firstStatus(bs []model.Bundle) string {
	if len(bs) == 0 {
		return "none"
	}
	return bs[0].Status
}
