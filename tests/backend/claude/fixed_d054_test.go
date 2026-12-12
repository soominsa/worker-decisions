package claude_test

// D-054 (REQ-07-141): a chat turn carries the session's open todos, at most 10 lines oldest
// first plus a "그 밖에 N개" line; a delegation session's turn gets none.

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"claude-remote/ai"
	"claude-remote/claude"
	"claude-remote/db"
	"claude-remote/db/dbtest"
	"claude-remote/models"
)

type fixedD054Provider struct {
	mu    sync.Mutex
	facts map[string]string // message → per-turn appended text
}

func (p *fixedD054Provider) Execute(ctx context.Context, _, message, _, _ string, onEvent func(ai.OutputEvent)) (string, error) {
	p.mu.Lock()
	p.facts[message] = ai.TurnPrefixFromContext(ctx) + "\n" + ai.SharedFactsFromContext(ctx)
	p.mu.Unlock()
	onEvent(ai.OutputEvent{Type: "assistant_text", Content: "ok"})
	return "", nil
}

func fixedD054Turn(t *testing.T, pm *claude.ProcessManager, p *fixedD054Provider, sid, msg string) string {
	t.Helper()
	if err := pm.StartProcess(sid, t.TempDir(), msg, "", "", "claude", ""); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		p.mu.Lock()
		got, seen := p.facts[msg]
		p.mu.Unlock()
		if st := pm.GetProcessState(sid); seen && (st == nil || st.State != claude.StateRunning) {
			return got
		}
	}
	t.Fatalf("turn %q never finished", msg)
	return ""
}

func TestFixed_D054_OpenTodosInTurnPromptCapped(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	p := &fixedD054Provider{facts: map[string]string{}}
	pm := claude.NewProcessManager(func(string) ai.StreamProvider { return p }, nil, d, nil, nil)
	mk := func(sid string, n int) {
		for i := 0; i < n; i++ {
			if _, err := d.CreateTodo(models.Todo{ProjectName: "projects/app", Title: fmt.Sprintf("item-%02d", i), DueDate: "2026-11-24", SessionID: sid, Source: db.TodoSourceChat}); err != nil {
				t.Fatal(err)
			}
		}
	}
	chat, _ := d.CreateSession("projects/app", "대화")
	mk(chat.ID, 11)
	got := fixedD054Turn(t, pm, p, chat.ID, "대화 턴")
	if n := strings.Count(got, "\n- item-"); n != 10 {
		t.Errorf("item lines = %d, want 10\n%s", n, got)
	}
	if !strings.Contains(got, "그 밖에 1개") {
		t.Errorf("no overflow line:\n%s", got)
	}
	if strings.Index(got, "item-00") > strings.Index(got, "item-01") {
		t.Errorf("not oldest first:\n%s", got)
	}
	role, _ := d.CreateSession("projects/app", "📋 카드")
	if _, err := d.ExecForTest(`UPDATE sessions SET role = 'planner' WHERE id = ?`, role.ID); err != nil {
		t.Fatal(err)
	}
	mk(role.ID, 2)
	if got := fixedD054Turn(t, pm, p, role.ID, "위임 턴"); strings.Contains(got, "item-") {
		t.Errorf("delegation session got todos:\n%s", got)
	}
}
