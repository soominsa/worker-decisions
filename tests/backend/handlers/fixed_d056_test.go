package handlers

// D-056 (REQ-07-172): a todo's bug turning fixed writes a dispatch event and the processor
// sends that session one prompt; a turn end with only waiting or Sam-owned todos sends
// nothing and asks no generator.

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"claude-remote/claude"
	"claude-remote/config"
	"claude-remote/db"
	"claude-remote/models"
	"claude-remote/workspace"
)

var (
	fixedD056Session = regexp.MustCompile(`(?m)^\[세션\] (\S+)$`)
	fixedD056Todo    = regexp.MustCompile(`(?m)^- (\S+) `)
)

func TestFixed_D056_ReleaseSendsTurnEndWaitingNoop(t *testing.T) {
	d, err := db.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	var started, calls []string
	q := &QueueHandler{db: d, resolver: workspace.NewResolver([]config.Workspace{{Name: "projects", Path: t.TempDir()}}),
		getProcessState: func(string) *claude.ProcessInfo { return nil },
		startTurn:       func(_ *models.Session, _ string, msg string) error { started = append(started, msg); return nil }}
	control, _ := d.CreateSession("projects/worker", "관제")
	h := NewControlBoardHandler(d, &ExecPipelineHandler{db: d, cfg: &config.Config{}}, q, func() string { return control.ID }, time.UTC, nil)
	h.SetAutoDispatch(&config.Config{OpenExec: config.OpenExecConfig{HumanWaitAutoKinds: []string{humanWaitKindSessionDispatch}}},
		func(_ context.Context, _, _, prompt string) (string, error) {
			calls = append(calls, prompt)
			sid := fixedD056Session.FindStringSubmatch(prompt)[1]
			var ids []string
			for _, m := range fixedD056Todo.FindAllStringSubmatch(prompt, -1) {
				ids = append(ids, `"`+m[1]+`"`)
			}
			return fmt.Sprintf("```dispatch\n[{\"session_id\":%q,\"todo_ids\":[%s],\"prompt\":\"남은 일 이어서 진행\",\"reason\":\"대기 풀림\",\"class\":\"B\"}]\n```", sid, strings.Join(ids, ",")), nil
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
	if len(started) != 0 || len(calls) != 0 {
		t.Fatalf("waiting-only turn end: started %q, generator calls %d", started, len(calls))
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
	if len(started) != 1 || started[0] != "남은 일 이어서 진행" {
		t.Fatalf("started %q, want one prompt", started)
	}
	if evs, _ := d.ListSessionDispatchEvents(); len(evs) != 0 {
		t.Errorf("event rows left: %+v", evs)
	}
}
