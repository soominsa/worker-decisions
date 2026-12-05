package handlers

// D-007 (REQ-02-037): starting an epic makes one epic branch + worktree and dispatches the
// plan's jobs as cards that keep the dependency order.

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"claude-remote/ai"
	"claude-remote/config"
	"claude-remote/db"
	"claude-remote/models"
	"claude-remote/workspace"
)

type fixedD007Resumer struct{}

func (fixedD007Resumer) ResumeCardWithMessage(*models.KanbanCard, string) error { return nil }

func TestFixed_D007_StartEpicMakesWorktreeAndOrderedCards(t *testing.T) {
	dir := t.TempDir()
	database, err := db.New(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	h := &ExecPipelineHandler{db: database, cfg: &config.Config{},
		resolver:    workspace.NewResolver([]config.Workspace{{Name: "projects", Path: dir}}),
		providerMgr: ai.NewProviderManager("claude"), kanban: fixedD007Resumer{}}
	repo := filepath.Join(dir, "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"commit", "-q", "--allow-empty", "-m", "init"}} {
		cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	epic, err := database.CreateEpic("projects/repo", "direction", nil)
	if err != nil {
		t.Fatal(err)
	}
	plan, _ := json.Marshal(execPlan{Jobs: []execJob{
		{ID: "A", Title: "Task A", Spec: "spec a"},
		{ID: "B", Title: "Task B", Spec: "spec b", DependsOn: []string{"A"}},
	}})
	if err := database.SetEpicPlan(epic.ID, string(plan)); err != nil {
		t.Fatal(err)
	}
	epic, _ = database.GetEpic(epic.ID)
	if err := h.startEpic(epic); err != nil {
		t.Fatalf("startEpic: %v", err)
	}
	got, _ := database.GetEpic(epic.ID)
	if got.BranchName == "" || got.WorktreePath == "" {
		t.Fatalf("branch=%q worktree=%q, want both", got.BranchName, got.WorktreePath)
	}
	cards, _ := database.GetKanbanCardsByEpic(epic.ID)
	if len(cards) != 2 {
		t.Fatalf("cards = %d, want 2", len(cards))
	}
	byTitle := map[string]*models.KanbanCard{}
	for i := range cards {
		byTitle[cards[i].Title] = &cards[i]
	}
	a, b := byTitle["Task A"], byTitle["Task B"]
	if a == nil || b == nil || len(b.DependsOn) != 1 || b.DependsOn[0] != a.ID {
		t.Fatalf("Task B must depend on Task A's card: %+v", cards)
	}
}
