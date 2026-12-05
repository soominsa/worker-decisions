package handlers

// D-006 (REQ-02-019): a planner session's turn runs with every write tool denied.

import (
	"context"
	"path/filepath"
	"testing"

	"claude-remote/ai"
	"claude-remote/config"
	"claude-remote/db"
)

func TestFixed_D006_PlannerTurnDeniesWriteTools(t *testing.T) {
	database, err := db.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	sess, err := database.CreateSession("projects/p", "planner")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecForTest(`UPDATE sessions SET role = 'planner' WHERE id = ?`, sess.ID); err != nil {
		t.Fatal(err)
	}
	var denied []string
	h := &ExecPipelineHandler{db: database, cfg: &config.Config{},
		runTurn: func(ctx context.Context, _, _, _, _, _, _, _ string) (string, string, error) {
			denied = ai.DisallowedToolsFromContext(ctx)
			return "plan", "", nil
		}}
	if _, _, err := h.execTurn(sess.ID, t.TempDir(), "계획해", "", ""); err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, d := range denied {
		have[d] = true
	}
	for _, w := range []string{"Write", "Edit", "MultiEdit", "NotebookEdit", "Bash"} {
		if !have[w] {
			t.Errorf("planner turn may use %s (denied=%v)", w, denied)
		}
	}
}
