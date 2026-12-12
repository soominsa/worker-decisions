package db_test

// D-037 (REQ-07-134): a chat session is active / later / none; archiving clears the state
// and unarchiving does not bring it back.

import (
	"path/filepath"
	"testing"
	"time"

	"claude-remote/db/dbtest"
)

func TestFixed_D037_WorkStateClearedByArchive(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	s, _ := d.CreateSession("p/a", "t")
	if err := d.SetSessionWorkState(s.ID, "active", time.Now()); err != nil {
		t.Fatal(err)
	}
	listed := func() bool {
		list, err := d.ListWorkSessions("p/a")
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range list {
			if w.ID == s.ID {
				return true
			}
		}
		return false
	}
	if !listed() {
		t.Fatal("active session not listed as working")
	}
	if err := d.UpdateSessionArchived(s.ID, true); err != nil {
		t.Fatal(err)
	}
	if listed() {
		t.Error("archived session kept its work state")
	}
	if err := d.UpdateSessionArchived(s.ID, false); err != nil {
		t.Fatal(err)
	}
	if listed() {
		t.Error("unarchive brought the work state back")
	}
	if err := d.SetSessionWorkState(s.ID, "bogus", time.Now()); err == nil {
		t.Error("an unknown work state was accepted")
	}
}
