package tasks

// D-058 (REQ-07-086): a task session runs on its own session branch; when it ends with no
// change (untracked included) and no commit of its own, the worktree and branch are removed;
// a change keeps them.

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"claude-remote/ai"
	"claude-remote/claude"
	"claude-remote/config"
	"claude-remote/db"
	"claude-remote/workspace"
)

type fixedD058Provider struct{}

func (fixedD058Provider) Execute(context.Context, string, string, string, string, func(ai.OutputEvent)) (string, error) {
	return "", nil
}

func TestFixed_D058_TaskSessionBranchReleasedWhenUntouched(t *testing.T) {
	for _, c := range []struct {
		name    string
		dirty   bool
		removed bool
	}{{"untouched", false, true}, {"untracked file", true, false}} {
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
			database, err := db.New(filepath.Join(t.TempDir(), "tasks.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { database.Close() })
			resolver := workspace.NewResolver([]config.Workspace{{Name: "ws", Path: root}})
			pm := claude.NewProcessManager(func(string) ai.StreamProvider { return fixedD058Provider{} }, nil, database, resolver, nil)
			s := NewScheduler(database, pm, resolver, time.UTC, nil)
			sess, _ := database.CreateSession("ws/proj", "Task: t")
			if _, _, err := s.sessionWorktree(proj, sess.ID); err != nil {
				t.Fatal(err)
			}
			sess, _ = database.GetSession(sess.ID)
			if sess.BranchName == "" || sess.WorktreePath == "" {
				t.Fatalf("task session not on a session branch: %+v", sess)
			}
			wt := filepath.Join(proj, sess.WorktreePath)
			if c.dirty {
				os.WriteFile(filepath.Join(wt, "new.txt"), []byte("x"), 0o644)
			}
			if got := s.releaseUntouchedWorktree(proj, sess.ID, sess.WorktreePath, sess.BranchName); got != c.removed {
				t.Fatalf("removed = %v, want %v", got, c.removed)
			}
			_, statErr := os.Stat(wt)
			if c.removed == (statErr == nil) {
				t.Errorf("worktree present=%v, want removed=%v", statErr == nil, c.removed)
			}
		})
	}
}
