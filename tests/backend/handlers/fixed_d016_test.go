package handlers_test

// D-016 (REQ-03-040): a dead-stalled epic that others depend on (not skippable) is not put
// away as deferred; it is escalated to the human. A skippable one is deferred.

import (
	"path/filepath"
	"testing"

	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/models"
	"claude-remote/workspace"
)

func TestFixed_D016_UnskippableDeadStallEscalates(t *testing.T) {
	for _, c := range []struct {
		name         string
		withChild    bool
		wantEscalate bool
		wantStatus   string
	}{
		{"child epic depends on it", true, true, "running"},
		{"nothing depends on it", false, false, "deferred"},
	} {
		t.Run(c.name, func(t *testing.T) {
			database, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { database.Close() })
			epic, _ := database.CreateEpic("test", "pool root", nil)
			database.TransitionEpic(epic.ID, "", "running", "test")
			if err := database.SetEpicBugPool(epic.ID, true); err != nil { // bug-pool roots are watched without a roadmap step
				t.Fatal(err)
			}
			if c.withChild {
				child, _ := database.CreateEpic("test", "child", nil)
				if err := database.SetEpicParent(child.ID, epic.ID, ""); err != nil {
					t.Fatal(err)
				}
			}
			rh := handlers.NewRoadmapHandler(database, workspace.NewResolver([]config.Workspace{{Name: "test", Path: t.TempDir()}}),
				func(string, string) (*models.Epic, error) { return nil, nil }, func(string) error { return nil }, func(string, string, string) {})
			escalated := 0
			rh.SetDeadStallWatchdog(func(e *models.Epic) (bool, string) { return e.ID == epic.ID, "{}" },
				func(e *models.Epic) { escalated++ })
			rh.Advance() // the watcher tick: dead-stall check of orphaned running epics first
			got, _ := database.GetEpic(epic.ID)
			if (escalated == 1) != c.wantEscalate || got.Status != c.wantStatus {
				t.Errorf("escalated=%d status=%q, want escalate=%v status=%q", escalated, got.Status, c.wantEscalate, c.wantStatus)
			}
		})
	}
}
