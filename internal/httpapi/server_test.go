package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
