package handlers_test

// D-047 (REQ-07-163): after a control-session turn, its last ```dispatch block is stored as
// each target session's latest proposal; a malformed block (not JSON, empty, over 50, an
// entry without session_id/prompt) is dropped whole; the last block wins.

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"claude-remote/config"
	"claude-remote/db"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/models"
)

func TestFixed_D047_DispatchBlockStoredOrDropped(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	control, _ := d.CreateSession("projects/worker", "관제")
	h := handlers.NewControlBoardHandler(d, handlers.NewExecPipelineHandler(d, nil, nil, nil, "", nil, nil, &config.Config{}, nil), nil, func() string { return control.ID }, time.UTC, nil)
	target := func(title string) (*models.Session, *models.Todo) {
		s, _ := d.CreateSession("projects/p", title)
		td, _ := d.CreateTodo(models.Todo{ProjectName: "projects/p", SessionID: s.ID, Title: "할 일", DueDate: "2026-11-28", Source: db.TodoSourceChat})
		return s, td
	}
	capture := func(text string) {
		if _, err := d.CreateMessage(control.ID, "assistant", text); err != nil {
			t.Fatal(err)
		}
		h.CaptureDispatch(control.ID)
	}
	entry := func(sid, tid, prompt string) string {
		return fmt.Sprintf(`{"session_id":%q,"todo_ids":[%q],"prompt":%q,"reason":"r"}`, sid, tid, prompt)
	}
	proposal := func(sid string) *db.DispatchProposal { p, _ := d.GetDispatchProposal(sid); return p }

	old, oldTd := target("이전 블록")
	a, aTd := target("A")
	capture("```dispatch\n[" + entry(old.ID, oldTd.ID, "옛 제안") + "]\n```\n정리\n```dispatch\n[" + entry(a.ID, aTd.ID, "이어서") + "]\n```")
	if p := proposal(a.ID); p == nil || p.Prompt != "이어서" {
		t.Fatalf("last block not stored: %+v", p)
	}
	if p := proposal(old.ID); p != nil {
		t.Errorf("an earlier block was stored: %+v", p)
	}
	for name, block := range map[string]string{
		"not json":     "[{\"session_id\":",
		"empty":        "[]",
		"blank prompt": "[" + entry("", "", "") + "]",
		"over 50":      "[" + strings.TrimSuffix(strings.Repeat(`{"session_id":"s","prompt":"p"},`, 51), ",") + "]",
	} {
		b, bTd := target(name)
		// a well-formed entry for b inside an otherwise bad block is dropped with it
		bad := strings.Replace(block, "[", "["+entry(b.ID, bTd.ID, "p")+",", 1)
		if block == "[]" {
			bad = "[]"
		}
		capture("```dispatch\n" + bad + "\n```")
		if p := proposal(b.ID); p != nil {
			t.Errorf("%s: block stored a proposal %+v", name, p)
		}
	}
}
