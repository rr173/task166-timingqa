package httpapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/service"
	"task166-timingqa/internal/store"
)

func TestBug03_StaleReviewReturnsConflict(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer st.Close()
	app := service.New(st)
	design := "clock clk_a 100 0\nclock clk_b 200 0\nreg ra clk_a\ncomb c1\nreg rb clk_b critical\nedge ra c1 80\nedge c1 rb 100"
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
	rule, err := app.Rule.Submit(service.RuleInput{SnapshotID: sn.ID, Type: model.RuleTypeFalsePath, FromRef: "ra", ToRef: "rb"})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	if err := app.Rule.PromoteToPending(rule.ID); err != nil {
		t.Fatalf("PromoteToPending() error = %v", err)
	}
	if _, err := app.Review.Submit(rule.ID, 2, model.DecisionApproved, "first", "approved"); err != nil {
		t.Fatalf("first review error = %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/rules/"+rule.ID+"/review", bytes.NewBufferString(`{"version":2,"status":"rework","reviewer":"second","comment":"stale"}`))
	resp := httptest.NewRecorder()
	New(app).Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusConflict {
		t.Fatalf("stale review status = %d, want %d; body=%s", resp.Code, http.StatusConflict, resp.Body.String())
	}
}
