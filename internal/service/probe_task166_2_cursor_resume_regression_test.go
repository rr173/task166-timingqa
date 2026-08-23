package service

import (
	"path/filepath"
	"testing"

	"task166-timingqa/internal/model"
	"task166-timingqa/internal/store"
)

func TestBug02_EnumerationCursorResumesAfterReopen(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "timingqa.db")
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("first Open() error = %v", err)
	}
	app := New(st)
	sn := createUnenumeratedSnapshot(t, app, "resume")
	first, _, err := app.Path.Enumerate(sn.ID, 1)
	if err != nil {
		t.Fatalf("first Enumerate() error = %v", err)
	}
	if first.Done || first.Position == 0 {
		t.Fatalf("first batch did not persist progress: %+v", first)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("first Close() error = %v", err)
	}

	reopened, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("reopen error = %v", err)
	}
	defer reopened.Close()
	cur, _, err := New(reopened).Path.Enumerate(sn.ID, 100)
	if err != nil {
		t.Fatalf("resumed Enumerate() error = %v", err)
	}
	if !cur.Done || cur.Position <= first.Position {
		t.Fatalf("reopened enumeration did not advance to completion: first=%+v resumed=%+v", first, cur)
	}
}

func createUnenumeratedSnapshot(t *testing.T, app *App, name string) *model.Snapshot {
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
	return sn
}
