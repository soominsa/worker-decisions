package handlers

// D-036 (REQ-07-150): a bug-verify recommendation is applied only with at least one full
// [VERIFY_EVIDENCE] line (path | command | result); the last [VERIFY_RESULT] wins; wontfix
// is never applied automatically; markers count only at a line start.

import "testing"

func TestFixed_D036_VerifyRecommendationNeedsEvidence(t *testing.T) {
	ev := "[VERIFY_EVIDENCE] backend/x_test.go | go test ./x -run TestX | ok 0.1s\n"
	for _, c := range []struct {
		name, msg, action string
		ok                bool
	}{
		{"no evidence", "[VERIFY_RESULT] action=redispatch", verifyActionRedispatch, false},
		{"evidence + redispatch", ev + "[VERIFY_RESULT] action=redispatch", verifyActionRedispatch, true},
		{"two-part evidence", "[VERIFY_EVIDENCE] a | b\n[VERIFY_RESULT] action=keep_open", verifyActionKeepOpen, false},
		{"last result wins", ev + "[VERIFY_RESULT] action=wontfix\n[VERIFY_RESULT] action=keep_open", verifyActionKeepOpen, true},
		{"wontfix never auto", ev + "[VERIFY_RESULT] action=wontfix", "wontfix", false},
		{"mid-line markers ignored", "본문: [VERIFY_EVIDENCE] a | b | c [VERIFY_RESULT] action=keep_open", "", false},
	} {
		rec, ok := parseVerifyRecommendation(c.msg)
		if ok != c.ok || rec.Action != c.action {
			t.Errorf("%s: ok=%v action=%q, want ok=%v action=%q", c.name, ok, rec.Action, c.ok, c.action)
		}
	}
}
