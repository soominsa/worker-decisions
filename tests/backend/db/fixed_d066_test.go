package db_test

// D-066 (REQ-07-134): a chat session's work state is computed from its todos when the list is read:
// a ready open todo → active, every open todo waiting → waiting, none → no state; an archived session has none.

import (
	"path/filepath"
	"testing"
	"time"

	"claude-remote/db"
	"claude-remote/db/dbtest"
	"claude-remote/models"
)

func TestFixed_D066_WorkStateComputedFromTodos(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	tomorrow := time.Now().Add(48 * time.Hour).Format("2006-01-02")
	mk := func(title, waitAfter string, todo bool) string {
		s, _ := d.CreateSession("ws/p", title)
		if todo {
			if _, err := d.CreateTodo(models.Todo{ProjectName: "ws/p", SessionID: s.ID, Title: title, DueDate: "2026-12-15", Source: db.TodoSourceChat, WaitAfter: waitAfter}); err != nil {
				t.Fatal(err)
			}
		}
		return s.ID
	}
	active, waiting, none, archived := mk("active", "", true), mk("waiting", tomorrow, true), mk("none", "", false), mk("archived", "", true)
	if err := d.UpdateSessionArchived(archived, true); err != nil {
		t.Fatal(err)
	}
	list, err := d.ListWorkSessions("ws/p")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, s := range list {
		got[s.ID] = s.WorkState
	}
	for id, want := range map[string]string{active: db.WorkStateActive, waiting: db.WorkStateWaiting, none: "", archived: ""} {
		if got[id] != want {
			t.Errorf("session %s state = %q, want %q (all: %v)", id, got[id], want, got)
		}
	}
}
