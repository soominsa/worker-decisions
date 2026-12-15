package handlers_test

// D-025 (REQ-07-001): human waits become attention items — a board card's user decision,
// a plan approval wait, a deploy-held roadmap — while an epic card question the lead
// answers is not one.

import (
	"path/filepath"
	"testing"

	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/models"
)

func TestFixed_D025_HumanWaitsBecomeAttentionItems(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	h := handlers.NewAttentionHandler(d, nil, nil, nil)
	exec := handlers.NewExecPipelineHandler(d, nil, nil, nil, "", nil, nil, &config.Config{}, nil)
	h.SetCardNeedsHuman(exec.CardNeedsHuman)

	approval, _ := d.CreateEpic("ws/p", "승인 대기", nil)
	d.TransitionEpic(approval.ID, "", "awaiting_approval", "test")
	running, _ := d.CreateEpic("ws/p", "도는 에픽", nil)
	d.TransitionEpic(running.ID, "", "running", "test")
	lead, _ := d.CreateEpicCard(&models.KanbanCard{ProjectName: "ws/p", Title: "리드 카드", Spec: "s", EpicID: running.ID})
	d.UpdateKanbanCardStatus(lead.ID, "user_decision", "리드가 답함", "")
	board, _ := d.CreateKanbanCard("ws/p", "보드 카드", "s", nil, "")
	d.UpdateKanbanCardStatus(board.ID, "user_decision", "보드", "")
	hold, _ := d.CreateRoadmap("ws/p", "배포 보류 로드맵", "")
	d.UpdateRoadmapStatus(hold.ID, "paused") // deploy_hold was removed (plans/102 CL1); a paused roadmap is the held one left

	if err := h.Reconcile(); err != nil {
		t.Fatal(err)
	}
	items, _ := d.ListAttention([]string{"open"}, 0)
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
