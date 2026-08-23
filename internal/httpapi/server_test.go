package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/service"
	"task166-timingqa/internal/store"
)

func TestReviewWorkbenchAndHealthAreReachable(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer st.Close()
	h := New(service.New(st)).Handler()

	page := httptest.NewRecorder()
	h.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "时序例外路径审查") {
		t.Fatalf("workbench response = %d %q", page.Code, page.Body.String())
	}

	health := httptest.NewRecorder()
	h.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if health.Code != http.StatusOK || !strings.Contains(health.Body.String(), "\"status\":\"ok\"") {
		t.Fatalf("health response = %d %q", health.Code, health.Body.String())
	}
}

// TestStaleReviewReturnsExplicitConflict 验证：规则已被批准后，陈旧审查再次提交，
// 接口必须明确返回 409 Conflict 及冲突上下文（已有最新决定），而非陈旧审查覆盖已有结论。
func TestStaleReviewReturnsExplicitConflict(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer st.Close()
	app := service.New(st)
	h := New(app).Handler()

	design := `clock clk_a 100 0
clock clk_b 200 0
reg ra clk_a
comb c1
reg rb clk_b critical
edge ra c1 80
edge c1 rb 100`
	sn, err := app.Snapshot.Create("conflict", "test", design)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := app.LoadDesign(sn.ID, design); err != nil {
		t.Fatalf("LoadDesign() error = %v", err)
	}
	if err := app.Snapshot.MarkReviewing(sn.ID); err != nil {
		t.Fatalf("MarkReviewing() error = %v", err)
	}
	if _, _, err := app.Path.Enumerate(sn.ID, 100); err != nil {
		t.Fatalf("Enumerate() error = %v", err)
	}

	rule, err := app.Rule.Submit(service.RuleInput{
		SnapshotID: sn.ID,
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
	cur, err := app.Rule.Get(rule.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	// 审查者 A 批准，规则版本递增。
	aBody, _ := json.Marshal(map[string]any{
		"version": cur.Version, "status": model.DecisionApproved, "reviewer": "alice", "comment": "同意",
	})
	a := httptest.NewRecorder()
	h.ServeHTTP(a, httptest.NewRequest(http.MethodPost, "/api/rules/"+rule.ID+"/review", bytes.NewReader(aBody)))
	if a.Code != http.StatusCreated {
		t.Fatalf("first review response = %d %q", a.Code, a.Body.String())
	}

	// 审查者 B 带着过期版本再次提交，接口应明确返回 409 + 冲突上下文。
	staleVer := cur.Version - 1
	bBody, _ := json.Marshal(map[string]any{
		"version": staleVer, "status": model.DecisionRework, "reviewer": "bob", "comment": "过期版本",
	})
	b := httptest.NewRecorder()
	h.ServeHTTP(b, httptest.NewRequest(http.MethodPost, "/api/rules/"+rule.ID+"/review", bytes.NewReader(bBody)))
	if b.Code != http.StatusConflict {
		t.Fatalf("stale review response = %d %q, 期望 409", b.Code, b.Body.String())
	}
	var resp map[string]any
	if err := json.Unmarshal(b.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !strings.Contains(b.Body.String(), "审查版本冲突") {
		t.Fatalf("响应未明确返回冲突: %q", b.Body.String())
	}
	conflict, ok := resp["conflict"].(map[string]any)
	if !ok {
		t.Fatalf("响应缺少冲突上下文: %q", b.Body.String())
	}
	if int(conflict["expected_version"].(float64)) != staleVer {
		t.Fatalf("冲突上下文期望版本不匹配: %+v", conflict)
	}
	if int(conflict["current_version"].(float64)) == staleVer {
		t.Fatalf("冲突上下文当前版本应不同于陈旧版本: %+v", conflict)
	}
	latest, ok := conflict["latest"].(map[string]any)
	if !ok || latest["reviewer"] != "alice" || latest["status"] != model.DecisionApproved {
		t.Fatalf("冲突上下文未携带已有最新决定: %+v", conflict["latest"])
	}

	// 陈旧审查不得覆盖已有结论：历史仍只有 A 的一条批准。
	hist := httptest.NewRecorder()
	h.ServeHTTP(hist, httptest.NewRequest(http.MethodGet, "/api/rules/"+rule.ID+"/reviews", nil))
	var decisions []map[string]any
	if err := json.Unmarshal(hist.Body.Bytes(), &decisions); err != nil {
		t.Fatalf("decode history: %v", err)
	}
	if len(decisions) != 1 || decisions[0]["reviewer"] != "alice" || decisions[0]["status"] != model.DecisionApproved {
		t.Fatalf("陈旧审查覆盖了已有结论: %+v", decisions)
	}
}
