package handlers

// D-022 (REQ-05-089): the daily check runs once after 04:00 KST, and never rewrites a
// protected REQ (Sam 결정·분류, 보안, 데이터 손실, 사람 확인 wording, or an open bug citing it).

import (
	"testing"
	"time"

	"claude-remote/specdoc"
)

func TestFixed_D022_DailyOnceAndProtectedReqsNotRewritten(t *testing.T) {
	kst := time.FixedZone("KST", 9*3600)
	at := func(d, h int) time.Time { return time.Date(2026, 12, d, h, 0, 0, 0, kst) }
	if specPeriodicDue(at(5, 3), time.Time{}, false) {
		t.Error("due before 04:00 KST")
	}
	if !specPeriodicDue(at(5, 4), time.Time{}, false) {
		t.Error("not due at 04:00 KST with no run yet")
	}
	if specPeriodicDue(at(5, 9), at(5, 4), true) {
		t.Error("due again on a day that already ran")
	}
	if !specPeriodicDue(at(6, 5), at(5, 4), true) {
		t.Error("not due on the next day")
	}
	for _, c := range []struct {
		text, id  string
		cited     map[string]string
		protected bool
	}{
		{"- 동작: X (Sam 결정 2026-11-24)", "REQ-01-001", nil, true},
		{"- 동작: 데이터 손실을 막는다", "REQ-01-002", nil, true},
		{"- 동작: 평범한 문장", "REQ-01-003", map[string]string{"REQ-01-003": "abcd1234"}, true},
		{"- 동작: 평범한 문장", "REQ-01-004", nil, false},
	} {
		got := specPeriodicProtected(specdoc.Req{ID: c.id, Text: c.text}, c.cited)
		if (got != "") != c.protected {
			t.Errorf("%s %q: protected=%q, want %v", c.id, c.text, got, c.protected)
		}
	}
}
