package service

import (
	"testing"
	"task166-timingqa/internal/store"
)

func TestBug07_FreezePersistsFrozenLifecycle(t *testing.T) {
	st, err := store.Open("")
	if err != nil { t.Fatalf("Open() error = %v", err) }
	defer st.Close()
	app := New(st)
	sn := createReviewableSnapshot(t, app, "freeze")
	if err := app.Snapshot.Freeze(sn.ID); err != nil { t.Fatalf("Freeze() error = %v", err) }
	got, err := app.Snapshot.Get(sn.ID)
	if err != nil { t.Fatalf("Get() error = %v", err) }
	if got.Status != "frozen" { t.Fatalf("freeze did not persist frozen state: %+v", got) }
}
