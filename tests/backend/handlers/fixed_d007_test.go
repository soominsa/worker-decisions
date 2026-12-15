package handlers_test

// D-007 (REQ-02-037): approving an epic starts it with one epic branch + worktree and
// dispatches the plan's jobs as cards that keep the dependency order.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"claude-remote/activity"
	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/models"
	"claude-remote/workspace"
)

func TestFixed_D007_ApproveMakesWorktreeAndOrderedCards(t *testing.T) {
	dir := t.TempDir()
	d, err := dbtest.Open(t, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	repo := filepath.Join(dir, "repo")
	os.MkdirAll(repo, 0o755)
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"commit", "-q", "--allow-empty", "-m", "init"}} {
		cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	cfg := &config.Config{}
	resolver := workspace.NewResolver([]config.Workspace{{Name: "projects", Path: dir}})
	k := handlers.NewKanbanHandler(d, nil, resolver, cfg, nil)
	h := handlers.NewExecPipelineHandler(d, nil, resolver, k, t.TempDir(), nil, activity.NewLogger(d, nil), cfg, nil)

	epic, _ := d.CreateEpic("projects/repo", "direction", nil)
	plan, _ := json.Marshal(map[string]any{"jobs": []map[string]any{
		{"id": "A", "title": "Task A", "spec": "spec a"},
		{"id": "B", "title": "Task B", "spec": "spec b", "depends_on": []string{"A"}},
	}})
	d.SetEpicPlan(epic.ID, string(plan))
	d.TransitionEpic(epic.ID, "", "awaiting_approval", "test")

	rec := httptest.NewRecorder()
	h.HandleItem(rec, httptest.NewRequest(http.MethodPost, "/api/epics/"+epic.ID+"/approve", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("approve = %d %s", rec.Code, rec.Body)
	}
	got, _ := d.GetEpic(epic.ID)
	if got.BranchName == "" || got.WorktreePath == "" {
		t.Fatalf("branch=%q worktree=%q, want both", got.BranchName, got.WorktreePath)
	}
	cards, _ := d.GetKanbanCardsByEpic(epic.ID)
	byTitle := map[string]*models.KanbanCard{}
	for i := range cards {
		byTitle[cards[i].Title] = &cards[i]
	}
	a, b := byTitle["Task A"], byTitle["Task B"]
	if len(cards) != 2 || a == nil || b == nil || len(b.DependsOn) != 1 || b.DependsOn[0] != a.ID {
		t.Fatalf("want 2 cards with Task B depending on Task A: %+v", cards)
	}
}
