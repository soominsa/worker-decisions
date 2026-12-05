package handlers

// D-025 (REQ-07-001): human waits become attention items — a board card's user decision,
// a plan approval wait, a deploy-held roadmap — while an epic card question the lead
// answers is not one.

import (
	"path/filepath"
	"testing"

	"claude-remote/db"
	"claude-remote/models"
)

func TestFixed_D025_HumanWaitsBecomeAttentionItems(t *testing.T) {
	database, err := db.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	h := NewAttentionHandler(database, nil, nil, nil)
	h.SetCardNeedsHuman((&ExecPipelineHandler{db: database}).CardNeedsHuman)

	approval, _ := database.CreateEpic("ws/p", "승인 대기", nil)
	database.UpdateEpicStatus(approval.ID, "awaiting_approval")
	running, _ := database.CreateEpic("ws/p", "도는 에픽", nil)
	database.UpdateEpicStatus(running.ID, "running")
	lead, _ := database.CreateEpicCard(&models.KanbanCard{ProjectName: "ws/p", Title: "리드 카드", Spec: "s", EpicID: running.ID})
	database.UpdateKanbanCardStatus(lead.ID, "user_decision", "리드가 답함", "")
	board, _ := database.CreateKanbanCard("ws/p", "보드 카드", "s", nil, "")
	database.UpdateKanbanCardStatus(board.ID, "user_decision", "보드", "")
	hold, _ := database.CreateRoadmap("ws/p", "배포 보류 로드맵", "")
	database.UpdateRoadmapStatus(hold.ID, "deploy_hold")

	if err := h.Reconcile(); err != nil {
		t.Fatal(err)
	}
	items, _ := database.ListAttention([]string{"open"}, 0)
	open := map[string]bool{}
	for _, it := range items {
		open[it.SourceKind+":"+it.SourceID] = true
	}
	for _, want := range []string{"epic_approval:" + approval.ID, "card_decision:" + board.ID, "roadmap_hold:" + hold.ID} {
		if !open[want] {
			t.Errorf("no open item %s (open: %v)", want, open)
		}
	}
	if open["card_decision:"+lead.ID] {
		t.Error("an epic card question the lead answers opened an item")
	}
}
