package db_test

// D-024 (REQ-06-073): the epic timeline stats per (kind, name) are sorted by total duration
// descending, and time resting in done/failed/abandoned is not counted.

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"claude-remote/db"
	"claude-remote/db/dbtest"
)

func TestFixed_D024_TimelineStatsSortedAndTerminalRestExcluded(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	epic, _ := d.CreateEpic("ws/p", "e", nil)
	d.TransitionEpic(epic.ID, "", "running", "test")
	d.MarkEpicDoneWithLandingSHAs(epic.ID, "", "test", "m", "b")
	t0 := time.Now().Add(-time.Hour)
	span := func(name string, ms int, fail bool) {
		id, err := d.BeginPrintLLMSpan(epic.ID, name, "m", t0)
		if err != nil {
			t.Fatal(err)
		}
		end := db.LLMSpanEnd{End: t0.Add(time.Duration(ms) * time.Millisecond), InputTokens: 10}
		if fail {
			end.Err = errors.New("boom")
		}
		if err := d.EndLLMSpan(id, t0, end); err != nil {
			t.Fatal(err)
		}
	}
	span("planner", 300, false)
	span("reviewer", 2000, true)
	span("reviewer", 500, false)

	// a day later: "done" has rested 24h — that must not be counted
	tl, err := d.GetExecTimeline(epic.ID, time.Now().Add(24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, s := range tl.Stats {
		order = append(order, s.Name)
		if s.Name == "done" {
			t.Errorf("rest in done counted: %+v", s)
		}
	}
	if len(order) < 2 || order[0] != "reviewer" || order[1] != "planner" {
		t.Fatalf("order %v, want reviewer, planner first (total desc)", order)
	}
	for i := 1; i < len(tl.Stats); i++ {
		if tl.Stats[i].TotalMs > tl.Stats[i-1].TotalMs {
			t.Errorf("not sorted by total desc: %v", order)
		}
	}
	r := tl.Stats[0]
	if r.Count != 2 || r.TotalMs != 2500 || r.MaxMs != 2000 || r.Errors != 1 || r.InputTokens != 20 {
		t.Errorf("reviewer stat %+v", r)
	}
}
