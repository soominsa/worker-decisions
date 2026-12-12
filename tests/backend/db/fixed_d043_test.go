package db_test

// D-043 (REQ-07-159): a todo waiting for a date or an unconfirmed operating case is waiting
// (not carried over, carry 0) until the date comes or the case is confirmed.

import (
	"path/filepath"
	"testing"

	"claude-remote/db"
	"claude-remote/db/dbtest"
	"claude-remote/models"
)

func TestFixed_D043_DateAndCaseWaits(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	const today = "2026-11-28"
	for _, c := range []struct {
		name, after, waitCase string
		met, waiting          bool
		reason                string
	}{
		{name: "date tomorrow", after: "2026-11-29", waiting: true, reason: "date"},
		{name: "date today", after: today},
		{name: "case unmet", waitCase: "운영 사례 1건", waiting: true, reason: "case"},
		{name: "case met", waitCase: "운영 사례 1건", met: true},
	} {
		td, err := d.CreateTodo(models.Todo{ProjectName: "projects/app", Title: c.name, DueDate: "2026-11-24", Source: db.TodoSourceChat, WaitAfter: c.after, WaitCase: c.waitCase})
		if err != nil {
			t.Fatal(err)
		}
		if c.met {
			yes := true
			if err := d.UpdateTodo(td.ID, db.TodoPatch{WaitCaseMet: &yes}); err != nil {
				t.Fatal(err)
			}
		}
		got, _ := d.GetTodo(td.ID)
		db.FillTodoComputed(got, today)
		if got.Waiting != c.waiting || got.WaitReason != c.reason {
			t.Errorf("%s: waiting=%v reason=%q, want %v %q", c.name, got.Waiting, got.WaitReason, c.waiting, c.reason)
		}
		if c.waiting && got.CarryDays != 0 {
			t.Errorf("%s: a waiting todo carried %d days", c.name, got.CarryDays)
		}
		if !c.waiting && got.CarryDays == 0 {
			t.Errorf("%s: a released todo did not count from its due date", c.name)
		}
	}
}
