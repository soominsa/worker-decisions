package handlers

// D-034 (REQ-07-149): each auto-proceed is recorded once per step (same id+rev twice is one
// row), and the daily summary covers the previous KST day from 09:00 KST.

import (
	"path/filepath"
	"testing"
	"time"

	"claude-remote/db"
)

func TestFixed_D034_AutoProceedOncePerStepAndDailySummaryWindow(t *testing.T) {
	database, err := db.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	src := db.AttentionSource{Kind: "card_decision", ID: "card-1", Rev: "3", Project: "ws/p", Title: "자동 진행"}
	first, err := database.RecordAutoProceeded(src, time.Now())
	if err != nil || !first {
		t.Fatalf("first record = %v, %v", first, err)
	}
	if again, _ := database.RecordAutoProceeded(src, time.Now()); again {
		t.Error("the same step was recorded twice")
	}
	kst := time.FixedZone("KST", 9*3600)
	if _, _, _, ok := autoSummaryDue(time.Date(2026, 11, 28, 8, 59, 0, 0, kst)); ok {
		t.Error("summary due before 09:00 KST")
	}
	from, to, key, ok := autoSummaryDue(time.Date(2026, 11, 28, 9, 0, 0, 0, kst))
	if !ok || key != "auto_daily_summary:2026-11-27" || to.Sub(from) != 24*time.Hour {
		t.Errorf("09:00 KST: ok=%v key=%q window=%v..%v, want the previous KST day", ok, key, from, to)
	}
}
