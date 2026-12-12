package handlers

// D-010 (REQ-02-049): repeated up/down judgements on one card are counted; past the cap the
// card is parked for a human instead of being forced on.

import (
	"path/filepath"
	"testing"

	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/models"
)

func TestFixed_D010_PingPongCapParksForHuman(t *testing.T) {
	for _, c := range []struct {
		name    string
		initial int
		parked  bool
	}{{"under the cap", 0, false}, {"reaches the cap", execEscalationGuard - 1, true}} {
		t.Run(c.name, func(t *testing.T) {
			database, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { database.Close() })
			epic, _ := database.CreateEpic("projects/p", "root", nil)
			card, _ := database.CreateEpicCard(&models.KanbanCard{ProjectName: "projects/p", Title: "c",
				Spec: "s", EpicID: epic.ID, Status: "todo", Kind: "composite"})
			for i := 0; i < c.initial; i++ {
				if err := database.IncrementCardEscalationCount(card.ID); err != nil {
					t.Fatal(err)
				}
			}
			h := &ExecPipelineHandler{db: database, cfg: &config.Config{}}
			parked, err := h.checkPingPongGuard(card, "demote")
			if err != nil {
				t.Fatal(err)
			}
			got, _ := database.GetKanbanCard(card.ID)
			if got.EscalationCount != c.initial+1 {
				t.Errorf("escalation count %d, want %d", got.EscalationCount, c.initial+1)
			}
			if parked != c.parked || (c.parked && got.Status != "user_decision") || (!c.parked && got.Status == "user_decision") {
				t.Errorf("parked=%v status=%q, want parked=%v", parked, got.Status, c.parked)
			}
		})
	}
}
