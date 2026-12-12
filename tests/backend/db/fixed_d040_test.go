package db_test

// D-040 (REQ-07-137): last activity is the later of the last message and the last [계속]/state
// set; a rename is not activity; [계속] restarts the count; time alone never changes the state.

import (
	"path/filepath"
	"testing"
	"time"

	"claude-remote/db/dbtest"
)

func TestFixed_D040_LastActivityAndNoAutoDemote(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	s, _ := d.CreateSession("p/a", "t")
	old := time.Now().Add(-8 * 24 * time.Hour).UTC().Truncate(time.Second)
	if err := d.SetSessionWorkState(s.ID, "active", old); err != nil {
		t.Fatal(err)
	}
	if _, err := d.ExecForTest(`UPDATE sessions SET created_at = ? WHERE id = ?`, old.Add(-time.Hour).Format(time.RFC3339), s.ID); err != nil {
		t.Fatal(err)
	}
	get := func() (time.Time, string) {
		list, err := d.ListWorkSessions("p/a")
		if err != nil || len(list) != 1 {
			t.Fatalf("ListWorkSessions = %v, %v", list, err)
		}
		return list[0].LastActivityAt, list[0].WorkState
	}
	if at, st := get(); !at.Equal(old) || st != "active" {
		t.Fatalf("activity %v state %q, want %v active (8 days idle is not demoted)", at, st, old)
	}
	if err := d.UpdateSessionTitle(s.ID, "renamed"); err != nil {
		t.Fatal(err)
	}
	if at, _ := get(); !at.Equal(old) {
		t.Errorf("rename moved activity to %v", at)
	}
	now := time.Now().UTC().Truncate(time.Second)
	if err := d.SetSessionWorkState(s.ID, "active", now); err != nil { // [계속]
		t.Fatal(err)
	}
	if at, _ := get(); !at.Equal(now) {
		t.Errorf("[계속] activity %v, want %v", at, now)
	}
}
