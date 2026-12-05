package db

// D-024 (REQ-06-073): timeline stats per (kind, name) are sorted by total duration
// descending, and time resting in done/failed/abandoned is not counted.

import "testing"

func TestFixed_D024_TimelineStatsSortedAndTerminalRestExcluded(t *testing.T) {
	events := []TimelineEvent{
		{Kind: TimelineEpicStatus, Name: "running", DurationMs: 1000, OK: true},
		{Kind: TimelineEpicStatus, Name: "done", DurationMs: 900000, OK: true},
		{Kind: TimelineEpicStatus, Name: "failed", DurationMs: 900000, OK: true},
		{Kind: "llm_turn", Name: "planner", DurationMs: 300, OK: true},
		{Kind: "llm_turn", Name: "reviewer", DurationMs: 2000, OK: false, InputTokens: 10},
		{Kind: "llm_turn", Name: "reviewer", DurationMs: 500, OK: true, EndedAt: "x"},
	}
	stats := timelineStats(events)
	var order []string
	for _, s := range stats {
		order = append(order, s.Name)
		if s.Name == "done" || s.Name == "failed" {
			t.Errorf("terminal rest %q counted", s.Name)
		}
	}
	if len(stats) != 3 || order[0] != "reviewer" || order[1] != "running" || order[2] != "planner" {
		t.Fatalf("order %v, want [reviewer running planner]", order)
	}
	r := stats[0]
	if r.Count != 2 || r.TotalMs != 2500 || r.MaxMs != 2000 || r.Errors != 1 || r.Open != 1 || r.InputTokens != 10 {
		t.Errorf("reviewer stat %+v", r)
	}
}
