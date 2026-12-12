package handlers_test

// D-056 (REQ-07-172): a todo's bug turning fixed writes a dispatch event and the processor
// sends that session one prompt; a turn end with only waiting or Sam-owned todos sends
// nothing and asks no generator.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"claude-remote/ai"
	"claude-remote/claude"
	"claude-remote/config"
	"claude-remote/db"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/models"
	"claude-remote/workspace"
)

var (
	fixedD056Session = regexp.MustCompile(`(?m)^\[세션\] (\S+)$`)
	fixedD056Todo    = regexp.MustCompile(`(?m)^- (\S+) `)
)

type fixedD056Provider struct {
	mu   sync.Mutex
	msgs []string
}

func (p *fixedD056Provider) Execute(_ context.Context, _, message, _, _ string, onEvent func(ai.OutputEvent)) (string, error) {
	p.mu.Lock()
	p.msgs = append(p.msgs, message)
	p.mu.Unlock()
	onEvent(ai.OutputEvent{Type: "assistant_text", Content: "ok"})
	return "", nil
}

func (p *fixedD056Provider) seen() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.msgs...)
}

func TestFixed_D056_ReleaseSendsTurnEndWaitingNoop(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	var calls []string
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "p"), 0o755)
	resolver := workspace.NewResolver([]config.Workspace{{Name: "projects", Path: root}})
	p := &fixedD056Provider{}
	pm := claude.NewProcessManager(func(string) ai.StreamProvider { return p }, nil, d, resolver, nil)
	q := handlers.NewQueueHandler(d, pm, resolver, ai.NewProviderManager("claude"), nil)
	control, _ := d.CreateSession("projects/worker", "관제")
	h := handlers.NewControlBoardHandler(d, handlers.NewExecPipelineHandler(d, nil, nil, nil, "", nil, nil, &config.Config{}, nil), q, func() string { return control.ID }, time.UTC, nil)
	h.SetAutoDispatch(&config.Config{OpenExec: config.OpenExecConfig{HumanWaitAutoKinds: []string{"session_todo_dispatch"}}},
		func(_ context.Context, _, _, prompt string) (string, error) {
			calls = append(calls, prompt)
			sid := fixedD056Session.FindStringSubmatch(prompt)[1]
			var ids []string
			for _, m := range fixedD056Todo.FindAllStringSubmatch(prompt, -1) {
				ids = append(ids, `"`+m[1]+`"`)
			}
			return fmt.Sprintf("```dispatch\n[{\"session_id\":%q,\"todo_ids\":[%s],\"prompt\":\"남은 일 이어서 진행\",\"reason\":\"대기 풀림\",\"class\":\"B\",\"actions\":[\"none\"]}]\n```", sid, strings.Join(ids, ",")), nil
		})
	chat := func(title string) *models.Session {
		s, _ := d.CreateSession("projects/p", title)
		d.SetSessionWorkState(s.ID, "active", time.Now())
		d.UpdateSessionAIProvider(s.ID, "claude")
		return s
	}
	bug := func() *models.Bug {
		b, _ := d.CreateBug(models.Bug{Title: "b", ProjectName: "projects/p"})
		return b
	}

	// turn end, only a waiting and a Sam-owned todo: nothing
	w := chat("기다림")
	d.CreateTodo(models.Todo{ProjectName: "projects/p", SessionID: w.ID, Title: "버그 기다림", DueDate: "2026-11-28", Source: db.TodoSourceChat, WaitBugID: bug().ID})
	d.CreateTodo(models.Todo{ProjectName: "projects/p", SessionID: w.ID, Title: "Sam 몫", DueDate: "2026-11-28", Source: db.TodoSourceChat, Owner: db.TodoOwnerSam})
	h.NoteTurnEnd(w.ID)
	h.RunAutoDispatch(context.Background())
	if len(p.seen()) != 0 || len(calls) != 0 {
		t.Fatalf("waiting-only turn end: model got %q, generator calls %d", p.seen(), len(calls))
	}

	// the awaited bug is fixed: the DB trigger writes the event, the processor sends once
	s := chat("작업")
	b := bug()
	d.CreateTodo(models.Todo{ProjectName: "projects/p", SessionID: s.ID, Title: "버그 고쳐지면 머지", DueDate: "2026-11-28", Source: db.TodoSourceChat, WaitBugID: b.ID})
	if err := d.UpdateBugStatus(b.ID, "fixed", "abc", "x_test.go"); err != nil {
		t.Fatal(err)
	}
	h.RunAutoDispatch(context.Background())
	h.RunAutoDispatch(context.Background())
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end) && len(p.seen()) == 0; time.Sleep(10 * time.Millisecond) {
	}
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if st := pm.GetProcessState(s.ID); st == nil || st.State != claude.StateRunning {
			break
		}
	}
	if got := p.seen(); len(got) != 1 || !strings.Contains(got[0], "남은 일 이어서 진행") {
		t.Fatalf("model got %q, want one dispatched prompt", got)
	}
	if evs, _ := d.ListSessionDispatchEvents(); len(evs) != 0 {
		t.Errorf("event rows left: %+v", evs)
	}
}
