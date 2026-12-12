package handlers_test

// D-034 (REQ-07-149): each auto-proceed is recorded once per step — the same step (id+rev)
// twice is one ledger row; a new step is a new row.

import (
	"path/filepath"
	"testing"
	"time"

	"claude-remote/db"
	"claude-remote/db/dbtest"
)

func TestFixed_D034_AutoProceedOncePerStep(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	src := db.AttentionSource{Kind: "card_decision", ID: "card-1", Rev: "3", Project: "ws/p", Title: "자동 진행"}
	if first, err := d.RecordAutoProceeded(src, time.Now()); err != nil || !first {
		t.Fatalf("first record = %v, %v", first, err)
	}
	if again, _ := d.RecordAutoProceeded(src, time.Now()); again {
		t.Error("the same step was recorded twice")
	}
	next := src
	next.Rev = "4"
	if created, _ := d.RecordAutoProceeded(next, time.Now()); !created {
		t.Error("the next step of the same card was not recorded")
	}
	if ok, _ := d.AutoProceededExists("card-1", "3"); !ok {
		t.Error("recorded step not found")
	}
}
