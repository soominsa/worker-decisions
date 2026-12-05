package handlers

// D-061 (REQ-07-175): the usage week starts at the reset day/hour (default Thu 22:00); spend
// over the day's share of the weekly budget holds new automatic work; last week's spend
// does not count.

import (
	"path/filepath"
	"testing"
	"time"

	"claude-remote/config"
	"claude-remote/db"
)

func TestFixed_D061_WeekStartAndDailyShareHold(t *testing.T) {
	kst, _ := time.LoadLocation("Asia/Seoul")
	at := func(m time.Month, d, h int) time.Time { return time.Date(2026, m, d, h, 0, 0, 0, kst) }
	if got := usageWeekStart(at(12, 4, 21), time.Thursday, 22); !got.Equal(at(12, 3, 22)) {
		t.Errorf("week start = %v, want Thu 22:00", got)
	}
	if got := usageWeekStart(at(12, 3, 21), time.Thursday, 22); !got.Equal(at(11, 26, 22)) {
		t.Errorf("before the reset hour = %v, want the previous week", got)
	}

	database, err := db.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	cfg := &config.Config{Timezone: "Asia/Seoul"}
	for k, v := range map[string]string{"openexec.weekly_usage_budget_usd": "700", "openexec.usage_reset_day": "thu",
		"openexec.usage_reset_hour": "22", "openexec.usage_burst_days": "0", "openexec.usage_burst_factor": "1"} {
		if err := cfg.SetSetting(k, v); err != nil {
			t.Fatal(k, err)
		}
	}
	now := at(12, 4, 12) // day 0 of the week from Thu 12-03 22:00: share $100
	s, _ := database.CreateSession("projects/test-project", "대화")
	u := NewUsageCap(database, cfg, func(string, string, string, string) {})
	u.now = func() time.Time { return now }
	spend := func(usd float64, ts time.Time) {
		if err := database.AddSessionTokens(s.ID, 0, 0, 0, 0, usd); err != nil {
			t.Fatal(err)
		}
		if _, err := database.Exec(`UPDATE session_usage_ledger SET ts = ? WHERE id = (SELECT MAX(id) FROM session_usage_ledger)`, ts.UTC().Format(time.RFC3339Nano)); err != nil {
			t.Fatal(err)
		}
	}
	spend(5000, now.Add(-15*time.Hour)) // before the reset: last week
	if u.Held() {
		t.Fatal("held on last week's spend")
	}
	spend(150, now)
	now = now.Add(time.Hour) // past the recheck interval
	if !u.Held() {
		t.Error("not held over the day's share")
	}
}
