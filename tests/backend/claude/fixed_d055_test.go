package claude_test

// D-055 (REQ-07-142): a chat turn also carries open plan items of other sessions on the same
// plan file (same project); other plan files, other projects, and sessions without plan
// items get none.

import (
	"context"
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

type fixedD055Provider struct {
	mu    sync.Mutex
	facts map[string]string
}

func (p *fixedD055Provider) Execute(ctx context.Context, _, message, _, _ string, onEvent func(ai.OutputEvent)) (string, error) {
	p.mu.Lock()
	p.facts[message] = ai.TurnPrefixFromContext(ctx) + "\n" + ai.SharedFactsFromContext(ctx)
	p.mu.Unlock()
	onEvent(ai.OutputEvent{Type: "assistant_text", Content: "ok"})
	return "", nil
}

func TestFixed_D055_SamePlanPeersOnly(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	p := &fixedD055Provider{facts: map[string]string{}}
	pm := claude.NewProcessManager(func(string) ai.StreamProvider { return p }, nil, d, nil, nil)
	turn := func(sid, msg string) string {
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
	sess := func(project string) *models.Session { s, _ := d.CreateSession(project, "s"); return s }
	todo := func(s *models.Session, title, src, ref, key string) {
		if _, err := d.CreateTodo(models.Todo{ProjectName: s.ProjectName, Title: title, DueDate: "2026-11-24", SessionID: s.ID, Source: src, SourceRef: ref, SourceKey: key}); err != nil {
			t.Fatal(err)
		}
	}
	me, peer, other, krill := sess("projects/app"), sess("projects/app"), sess("projects/app"), sess("projects/krill")
	todo(me, "mine", db.TodoSourcePlan, "plans/79.md#14", "A")
	todo(peer, "peer-item", db.TodoSourcePlan, "plans/79.md#13", "B")
	todo(other, "other-plan-item", db.TodoSourcePlan, "plans/80.md#1", "C")
	todo(krill, "krill-item", db.TodoSourcePlan, "plans/79.md#13", "D")
	got := turn(me.ID, "내 턴")
	if !strings.Contains(got, "peer-item") {
		t.Errorf("same-plan peer missing:\n%s", got)
	}
	for _, bad := range []string{"other-plan-item", "krill-item"} {
		if strings.Contains(got, bad) {
			t.Errorf("has %q:\n%s", bad, got)
		}
	}
	chatOnly := sess("projects/app")
	todo(chatOnly, "chat-only", db.TodoSourceChat, "", "")
	if got := turn(chatOnly.ID, "계획 없는 턴"); strings.Contains(got, "peer-item") {
		t.Errorf("session without plan items got peers:\n%s", got)
	}
}
