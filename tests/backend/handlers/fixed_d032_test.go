package handlers

// D-032 (REQ-07-147): each wait gets its A/B/C/D class from its kind and reason.

import "testing"

func TestFixed_D032_WaitClassRuleTable(t *testing.T) {
	for _, c := range []struct{ kind, sub, want string }{
		{"epic_approval", "", "A"},
		{"epic_merge", "", "A"},
		{"roadmap_hold", "deploy_hold", "A"},
		{"card_decision", humanWaitKindConflictKeepBoth, "B"},
		{"epic_landing_failed", "", "C"},
		{"lane_land_failed", "", "C"},
		{"card_decision", humanReasonDeadStall, "C"},
		{"epic_clarify", "", "D"},
		{"session_decision", "", "D"},
		{"roadmap_hold", "paused", "D"},
	} {
		if got := waitClassOf(c.kind, c.sub); got != c.want {
			t.Errorf("waitClassOf(%q, %q) = %q, want %q", c.kind, c.sub, got, c.want)
		}
	}
}
