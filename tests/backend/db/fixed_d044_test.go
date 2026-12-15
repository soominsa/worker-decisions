package db_test

// D-044 (REQ-07-160): a todo waiting on a bug is released when the bug is resolved_in_epic,
// unverified or fixed, and waits while it is open, watching or wontfix.

import (
	"path/filepath"
	"testing"

	"claude-remote/db"
	"claude-remote/db/dbtest"
	"claude-remote/models"
)

func TestFixed_D044_BugWaitReleasedOnFixedSide(t *testing.T) {
	for _, c := range []struct {
		status string
		ready  bool
	}{{"open", false}, {"watching", false}, {"wontfix", false}, {"resolved_in_epic", true}, {"unverified", true}, {"fixed", true}} {
		t.Run(c.status, func(t *testing.T) {
			d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { d.Close() })
			b, err := d.CreateBug(models.Bug{Title: "b", ProjectName: "projects/app"})
			if err != nil {
				t.Fatal(err)
			}
			if c.status != "open" {
				if err := d.TransitionBug(b.ID, db.BugTransition{To: c.status}); err != nil {
					t.Fatal(err)
				}
			}
			td, err := d.CreateTodo(models.Todo{ProjectName: "projects/app", Title: "버그 뒤", DueDate: "2026-11-28", Source: db.TodoSourceChat, WaitBugID: b.ID})
			if err != nil {
				t.Fatal(err)
			}
			got, _ := d.GetTodo(td.ID)
			db.FillTodoComputed(got, "2026-11-28")
			if got.Ready != c.ready || got.Waiting == c.ready {
				t.Errorf("ready=%v waiting=%v, want ready %v", got.Ready, got.Waiting, c.ready)
			}
			if !c.ready && (got.WaitReason != "bug" || got.WaitLabel != "버그 "+b.ID[:8]) {
				t.Errorf("wait reason/label = %q %q", got.WaitReason, got.WaitLabel)
			}
		})
	}
}
