package handlers

// D-009 (REQ-02-043): an open request is judged by the ancestors into leaf / open-here /
// emergent; when they disagree emergent wins, open-here needs every ancestor.

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/models"
	"claude-remote/workspace"
)

type fixedD009Resumer struct{}

func (fixedD009Resumer) ResumeCardWithMessage(*models.KanbanCard, string) error { return nil }

func TestFixed_D009_OpenRequestVerdictPriority(t *testing.T) {
	const (
		leaf     = `{"classification":"leaf","scope_reduced":false,"reason":"r"}`
		openHere = `{"classification":"open-here","scope_reduced":true,"reason":"r"}`
		emergent = `{"classification":"emergent","scope_reduced":false,"reason":"r"}`
	)
	for _, c := range []struct{ name, root, parent, want string }{
		{"leaf+emergent → emergent", leaf, emergent, "emergent"},
		{"open-here+open-here → open", openHere, openHere, "open"},
		{"open-here+leaf → leaf", openHere, leaf, "leaf"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			database, err := dbtest.Open(t, filepath.Join(dir, "test.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { database.Close() })
			root, _ := database.CreateEpic("projects/test-project", "root", nil)
			parent, _ := database.CreateEpic("projects/test-project", "parent", nil)
			if err := database.SetEpicParent(parent.ID, root.ID, ""); err != nil {
				t.Fatal(err)
			}
			card, _ := database.CreateEpicCard(&models.KanbanCard{ProjectName: "projects/test-project",
				Title: "c", Spec: "s", EpicID: parent.ID, Status: "todo", Kind: "composite"})
			h := &ExecPipelineHandler{db: database, cfg: &config.Config{}, kanban: fixedD009Resumer{},
				resolver: workspace.NewResolver([]config.Workspace{{Name: "projects", Path: dir}}),
				runTurn: func(_ context.Context, _, _, message, _, _, _, _ string) (string, string, error) {
					if !strings.Contains(message, "open request 판정") {
						return "no verdict", "cli", nil
					}
					if strings.Contains(message, "("+root.ID+")") {
						return "```json\n" + c.root + "\n```", "cli", nil
					}
					return "```json\n" + c.parent + "\n```", "cli", nil
				}}
			open, err := h.classifyOpenRequest(card)
			if err != nil {
				t.Fatal(err)
			}
			got, _ := database.GetKanbanCard(card.ID)
			_, gated := h.emergentHumanGated.Load(card.ID)
			outcome := "status=" + got.Status + " kind=" + got.Kind
			switch {
			case open:
				outcome = "open"
			case gated && got.Status == "user_decision":
				outcome = "emergent"
			case got.Status == "todo" && got.Kind == "leaf":
				outcome = "leaf"
			}
			if outcome != c.want {
				t.Errorf("outcome %s, want %s", outcome, c.want)
			}
		})
	}
}
