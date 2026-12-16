package tasks_test

// D-058 (REQ-07-086): a task run works in its own session branch worktree, never in the project
// checkout, and a worktree holding a change (untracked included) is kept. Removing an untouched
// worktree is cleanup, not the rule, so it is not pinned (Sam 2026-12-16 DL7).

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"claude-remote/ai"
	"claude-remote/claude"
	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/tasks"
	"claude-remote/workspace"
)

type fixedD058Provider struct {
	mu    sync.Mutex
	cwd   string
	dirty bool
}

func (p *fixedD058Provider) Execute(_ context.Context, projectPath, _, _, _ string, onEvent func(ai.OutputEvent)) (string, error) {
	p.mu.Lock()
	p.cwd = projectPath
	dirty := p.dirty
	p.mu.Unlock()
	if dirty {
		os.WriteFile(filepath.Join(projectPath, "new.txt"), []byte("x"), 0o644)
	}
	onEvent(ai.OutputEvent{Type: "assistant_text", Content: "ok"})
	return "", nil
}

func TestFixed_D058_TaskRunsInSessionWorktreeAndKeepsChanges(t *testing.T) {
	for _, c := range []struct {
		name  string
		dirty bool
	}{{"untouched", false}, {"untracked file", true}} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			proj := filepath.Join(root, "proj")
			os.MkdirAll(proj, 0o755)
			for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"commit", "-q", "--allow-empty", "-m", "init"}} {
				cmd := exec.Command("git", append([]string{"-C", proj, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("git %v: %v\n%s", args, err, out)
				}
			}
			d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "tasks.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { d.Close() })
			resolver := workspace.NewResolver([]config.Workspace{{Name: "ws", Path: root}})
			p := &fixedD058Provider{dirty: c.dirty}
			pm := claude.NewProcessManager(func(string) ai.StreamProvider { return p }, nil, d, resolver, nil)
			s := tasks.NewScheduler(d, pm, resolver, time.UTC, nil)
			task, err := d.CreateTask("t", "ws/proj", "할 일", "manual", "{}", "", "", "", "", "")
			if err != nil {
				t.Fatal(err)
			}
			run, err := s.RunTask(task, "manual")
			if err != nil {
				t.Fatal(err)
			}
			var cwd string
			finished := false
			for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
				p.mu.Lock()
				cwd = p.cwd
				p.mu.Unlock()
				runs, _ := d.GetTaskRuns(task.ID, 10)
				for _, r := range runs {
					if r.ID == run.ID && r.Status != "running" {
						finished = true
					}
				}
				if finished && cwd != "" {
					break
				}
			}
			if !finished || cwd == "" {
				t.Fatalf("run never finished (cwd %q)", cwd)
			}
			if !strings.Contains(cwd, string(filepath.Separator)+".") || filepath.Clean(cwd) == filepath.Clean(proj) {
				t.Fatalf("task ran in %q, want a session worktree, not the project checkout", cwd)
			}
			if !c.dirty {
				return
			}
			time.Sleep(500 * time.Millisecond) // give a wrongful cleanup time to happen
			if _, err := os.Stat(cwd); err != nil {
				t.Errorf("worktree with a change was removed: %v", err)
			}
		})
	}
}
