package handlers

// D-047 (REQ-07-163): a control session's last ```dispatch block is a JSON array; a block
// that is not JSON, empty, over 50 entries, or has an entry without session_id/prompt is
// dropped whole; the last block wins.

import (
	"strings"
	"testing"
)

func TestFixed_D047_DispatchBlockValidation(t *testing.T) {
	for _, c := range []struct {
		name, text string
		n          int
		bad        bool
	}{
		{"valid", "```dispatch\n[{\"session_id\":\"s1\",\"todo_ids\":[\"t1\"],\"prompt\":\"이어서\",\"reason\":\"r\"}]\n```", 1, false},
		{"not json", "```dispatch\n[{\"session_id\":\n```", 0, true},
		{"object not array", "```dispatch\n{\"session_id\":\"s1\",\"prompt\":\"p\"}\n```", 0, true},
		{"empty", "```dispatch\n[]\n```", 0, true},
		{"blank prompt", "```dispatch\n[{\"session_id\":\"s1\",\"prompt\":\"  \"}]\n```", 0, true},
		{"no session", "```dispatch\n[{\"prompt\":\"p\"}]\n```", 0, true},
		{"too many", "```dispatch\n[" + strings.TrimSuffix(strings.Repeat("{\"session_id\":\"s\",\"prompt\":\"p\"},", 51), ",") + "]\n```", 0, true},
		{"last block wins", "```dispatch\n[{\"session_id\":\"old\",\"prompt\":\"p\"}]\n```\n```dispatch\n[{\"session_id\":\"a\",\"prompt\":\"p\"},{\"session_id\":\"b\",\"prompt\":\"q\"}]\n```", 2, false},
	} {
		got, err := parseDispatchBlock(c.text)
		if (err != nil) != c.bad || len(got) != c.n {
			t.Errorf("%s: %d entries err=%v, want %d bad=%v", c.name, len(got), err, c.n, c.bad)
		}
	}
}
