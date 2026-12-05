package handlers

// D-011 (REQ-03-008): a card whose epic has ended is not resumed by an answer.

import (
	"errors"
	"path/filepath"
	"testing"

	"claude-remote/db"
	"claude-remote/models"
)

func TestFixed_D011_TerminalEpicCardNotResumed(t *testing.T) {
	for _, st := range []string{"done", "failed", "abandoned"} {
		t.Run(st, func(t *testing.T) {
			database, err := db.New(filepath.Join(t.TempDir(), "test.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { database.Close() })
			epic, _ := database.CreateEpic("projects/alpha", "dir", nil)
			card, _ := database.CreateEpicCard(&models.KanbanCard{ProjectName: "projects/alpha", Title: "A", Spec: "s", EpicID: epic.ID, Role: "backend"})
			if err := database.UpdateKanbanCardStatus(card.ID, "user_decision", "q", ""); err != nil {
				t.Fatal(err)
			}
			if err := database.UpdateEpicStatus(epic.ID, st); err != nil {
				t.Fatal(err)
			}
			card, _ = database.GetKanbanCard(card.ID)
			h := &KanbanHandler{db: database}
			if err := h.answerCardDecision(card, "go"); !errors.Is(err, errCardRetired) {
				t.Fatalf("err = %v, want errCardRetired", err)
			}
			if got, _ := database.GetKanbanCard(card.ID); got.Status != "user_decision" {
				t.Errorf("card moved to %q, want it left in user_decision", got.Status)
			}
		})
	}
}
