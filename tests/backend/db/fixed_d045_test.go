package db_test

// D-045 (REQ-07-161): a todo's owner is session (default) or sam; anything else is refused.

import (
	"path/filepath"
	"testing"

	"claude-remote/db/dbtest"
	"claude-remote/models"
)

func TestFixed_D045_TodoOwnerSessionOrSam(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	for _, c := range []struct{ in, want string }{{"", "session"}, {"session", "session"}, {"sam", "sam"}} {
		td, err := d.CreateTodo(models.Todo{ProjectName: "projects/app", Title: "x", DueDate: "2026-11-28", Owner: c.in})
		if err != nil || td.Owner != c.want {
			t.Errorf("owner %q → %v %v, want %q", c.in, td, err, c.want)
		}
	}
	for _, bad := range []string{"Sam", "human", " sam"} {
		if _, err := d.CreateTodo(models.Todo{ProjectName: "projects/app", Title: "x", DueDate: "2026-11-28", Owner: bad}); err == nil {
			t.Errorf("owner %q accepted", bad)
		}
	}
}
