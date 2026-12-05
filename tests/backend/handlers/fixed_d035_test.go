package handlers

// D-035 (REQ-07-170): an open A wait over 24h and an open D wait over 12h are overdue for
// the inspection talk; B/C waits and snoozed items are not.

import (
	"testing"
	"time"

	"claude-remote/models"
)

func TestFixed_D035_OverdueHumanWaitLimits(t *testing.T) {
	now := time.Now()
	it := func(class string, age time.Duration, state string) models.AttentionItem {
		return models.AttentionItem{WaitClass: class, CreatedAt: now.Add(-age), State: state}
	}
	for i, c := range []struct {
		it   models.AttentionItem
		want bool
	}{
		{it("A", 25*time.Hour, "open"), true},
		{it("A", 23*time.Hour, "open"), false},
		{it("D", 13*time.Hour, "open"), true},
		{it("D", 11*time.Hour, "open"), false},
		{it("B", 99*time.Hour, "open"), false},
		{it("C", 99*time.Hour, "open"), false},
		{it("D", 99*time.Hour, "snoozed"), false},
	} {
		if got := humanWaitOverdue(c.it, now); got != c.want {
			t.Errorf("case %d: overdue=%v, want %v", i, got, c.want)
		}
	}
}
