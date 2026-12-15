package db_test

// D-057 (REQ-07-143): a todo whose wait conditions are all released is ready; one still
// waiting, or with no condition at all, is not.

import (
	"path/filepath"
	"testing"

	"claude-remote/db"
	"claude-remote/db/dbtest"
	"claude-remote/models"
)

func TestFixed_D057_ReadyWhenAllWaitsReleased(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	running, _ := d.CreateEpic("projects/app", "running", nil)
	done, _ := d.CreateEpic("projects/app", "done", nil)
	if err := d.MarkEpicDoneWithLandingSHAs(done.ID, "", "test", "m", "b"); err != nil {
		t.Fatal(err)
	}
	mk := func(title, epic, after string) string {
		td, err := d.CreateTodo(models.Todo{ProjectName: "projects/app", Title: title, DueDate: "2026-11-24", Source: db.TodoSourceChat, BlockedOnEpicID: epic, WaitAfter: after})
		if err != nil {
			t.Fatal(err)
		}
		return td.ID
	}
	cases := map[string]bool{
		mk("no wait", "", ""):                              false,
		mk("waits running epic", running.ID, ""):           false,
		mk("waits done epic", done.ID, ""):                 true,
		mk("done epic, date ahead", done.ID, "2099-01-01"): false,
	}
	for id, want := range cases {
		got, _ := d.GetTodo(id)
		db.FillTodoComputed(got, "2026-11-28")
		if got.Ready != want {
			t.Errorf("%s: ready=%v, want %v", got.Title, got.Ready, want)
		}
	}
	if n, err := d.CountReadyTodos("2026-11-28"); err != nil || n != 1 {
		t.Errorf("CountReadyTodos = %d %v, want 1", n, err)
	}
}
