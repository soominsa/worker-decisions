package handlers_test

// D-061 (REQ-07-175): the usage week starts at the reset day/hour (Thu 22:00 here); spend over
// the day's share of the weekly budget holds new automatic work; spend from before the week
// start does not count.

import (
	"path/filepath"
	"testing"
	"time"

	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
)

func TestFixed_D061_WeekStartAndDailyShareHold(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	cfg := &config.Config{Timezone: "Asia/Seoul"}
	for k, v := range map[string]string{"openexec.weekly_usage_budget_usd": "700", "openexec.usage_reset_day": "thu",
		"openexec.usage_reset_hour": "22", "openexec.usage_burst_days": "0", "openexec.usage_burst_factor": "1"} {
		if err := cfg.SetSetting(k, v); err != nil {
			t.Fatal(k, err)
		}
	}
	s, _ := d.CreateSession("projects/test-project", "대화")
	spend := func(usd float64, at time.Time) {
		if err := d.AddSessionTokens(s.ID, 0, 0, 0, 0, usd); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Exec(`UPDATE session_usage_ledger SET ts = ? WHERE id = (SELECT MAX(id) FROM session_usage_ledger)`, at.UTC().Format(time.RFC3339Nano)); err != nil {
			t.Fatal(err)
		}
	}
	u := handlers.NewUsageCap(d, cfg, func(string, string, string, string) {})
	st, err := u.Status()
	if err != nil {
		t.Fatal(err)
	}
	kst, _ := time.LoadLocation("Asia/Seoul")
	ws := st.WeekStart.In(kst)
	if ws.Weekday() != time.Thursday || ws.Hour() != 22 || ws.Minute() != 0 || time.Since(ws) < 0 || time.Since(ws) > 7*24*time.Hour {
		t.Fatalf("week start %v, want the last Thu 22:00 KST", ws)
	}

	spend(5000, st.WeekStart.Add(-time.Hour)) // last week
	if st, _ := u.Status(); st.WeekSpentUSD != 0 || st.Held {
		t.Fatalf("last week's spend counted: %+v", st)
	}
	if u.Held("") {
		t.Fatal("held on last week's spend")
	}
	spend(st.AllowanceUSD+1, time.Now())
	if st, _ := u.Status(); !st.Held {
		t.Errorf("not held over the day's share: %+v", st)
	}
}
