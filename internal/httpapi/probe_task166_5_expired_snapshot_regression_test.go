package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"task166-timingqa/internal/service"
	"task166-timingqa/internal/store"
)

func TestBug05_ExpiredSnapshotRejectsFurtherAnalysis(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer st.Close()
	h := New(service.New(st)).Handler()

	create := httptest.NewRecorder()
	h.ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/api/snapshots", strings.NewReader(`{"name":"expiry","description":"test"}`)))
	if create.Code != http.StatusCreated {
		t.Fatalf("create status = %d: %s", create.Code, create.Body.String())
	}
	var snapshot struct{ ID string `json:"id"` }
	if err := json.NewDecoder(create.Body).Decode(&snapshot); err != nil {
		t.Fatalf("decode snapshot: %v", err)
	}

	load := httptest.NewRecorder()
	h.ServeHTTP(load, httptest.NewRequest(http.MethodPost, "/api/snapshots/"+snapshot.ID+"/load", strings.NewReader(`{"design":"clock clk 100\nreg ra clk\nreg rb clk\nedge ra rb 10"}`)))
	if load.Code != http.StatusOK {
		t.Fatalf("load status = %d: %s", load.Code, load.Body.String())
	}
	reviewable := httptest.NewRecorder()
	h.ServeHTTP(reviewable, httptest.NewRequest(http.MethodPost, "/api/snapshots/"+snapshot.ID+"/reviewable", nil))
	if reviewable.Code != http.StatusOK {
		t.Fatalf("reviewable status = %d: %s", reviewable.Code, reviewable.Body.String())
	}

	expire := httptest.NewRecorder()
	h.ServeHTTP(expire, httptest.NewRequest(http.MethodPost, "/api/snapshots/"+snapshot.ID+"/expire", nil))
	if expire.Code != http.StatusOK || !strings.Contains(expire.Body.String(), `"status":"expired"`) {
		t.Fatalf("expire response = %d: %s", expire.Code, expire.Body.String())
	}

	get := httptest.NewRecorder()
	h.ServeHTTP(get, httptest.NewRequest(http.MethodGet, "/api/snapshots/"+snapshot.ID, nil))
	if get.Code != http.StatusOK || !strings.Contains(get.Body.String(), `"status":"expired"`) {
		t.Fatalf("stored expiry status = %d: %s", get.Code, get.Body.String())
	}

	enumerate := httptest.NewRecorder()
	h.ServeHTTP(enumerate, httptest.NewRequest(http.MethodPost, "/api/snapshots/"+snapshot.ID+"/enumerate", nil))
	if enumerate.Code != http.StatusUnprocessableEntity || !strings.Contains(enumerate.Body.String(), "设计快照已过期") {
		t.Fatalf("expired snapshot accepted enumeration = %d: %s", enumerate.Code, enumerate.Body.String())
	}
}
