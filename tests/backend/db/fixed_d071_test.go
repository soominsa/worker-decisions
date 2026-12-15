package db_test

// D-071 (REQ-07-161): a todo's owner is session or sam. A ledger todo (chat·plan) left blank is session;
// a memo is always sam — blank becomes sam, session is refused; any other value is refused.

import (
	"path/filepath"
	"testing"

	"claude-remote/db"
	"claude-remote/db/dbtest"
	"claude-remote/models"
)

func TestFixed_D071_OwnerSessionOrSamMemoIsSam(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	s, _ := d.CreateSession("ws/p", "s")
	for _, c := range []struct {
		source, owner, want string
		fail                bool
	}{
		{db.TodoSourceChat, "", db.TodoOwnerSession, false},
		{db.TodoSourcePlan, "", db.TodoOwnerSession, false},
		{db.TodoSourceChat, db.TodoOwnerSam, db.TodoOwnerSam, false},
		{"manual", "", db.TodoOwnerSam, false},
		{"manual", db.TodoOwnerSession, "", true},
		{"manual", "bogus", "", true},
	} {
		td := models.Todo{ProjectName: "ws/p", Title: "t", DueDate: "2026-12-15", Source: c.source, Owner: c.owner}
		if db.IsLedgerSource(c.source) {
			td.SessionID = s.ID
			if c.source == db.TodoSourcePlan {
				td.SourceRef = "plans/1.md#2"
			}
		}
		got, err := d.CreateTodo(td)
		if c.fail {
			if err == nil {
				t.Errorf("%s/%s created %+v, want refused", c.source, c.owner, got)
			}
			continue
		}
		if err != nil || got.Owner != c.want {
			t.Errorf("%s/%s owner = %+v, %v; want %q", c.source, c.owner, got, err, c.want)
		}
	}
}
