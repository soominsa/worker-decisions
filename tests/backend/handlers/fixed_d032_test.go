package handlers_test

// D-032 (REQ-07-147): each wait gets its A/B/C/D class from its kind and reason — read off
// the attention items the reconcile opens.

import (
	"path/filepath"
	"testing"

	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/models"
)

func TestFixed_D032_WaitClassRuleTable(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	h := handlers.NewAttentionHandler(d, nil, nil, nil)
	h.SetCardNeedsHuman(handlers.NewExecPipelineHandler(d, nil, nil, nil, "", nil, nil, &config.Config{}, nil).CardNeedsHuman)

	approval, _ := d.CreateEpic("ws/p", "승인", nil)
	d.UpdateEpicStatus(approval.ID, "awaiting_approval")
	clarify, _ := d.CreateEpic("ws/p", "질문", nil)
	d.UpdateEpicStatus(clarify.ID, "clarifying")
	deploy, _ := d.CreateRoadmap("ws/p", "배포 보류", "")
	d.UpdateRoadmapStatus(deploy.ID, "deploy_hold")
	paused, _ := d.CreateRoadmap("ws/p", "일시정지", "")
	d.UpdateRoadmapStatus(paused.ID, "paused")
	running, _ := d.CreateEpic("ws/p", "도는 에픽", nil)
	d.UpdateEpicStatus(running.ID, "running")
	stall, _ := d.CreateEpicCard(&models.KanbanCard{ProjectName: "ws/p", Title: "재발 카드", Spec: "s", EpicID: running.ID})
	d.UpdateKanbanCardStatus(stall.ID, "user_decision", "죽은 멈춤 재발", "")
	if err := d.SetCardDeadStallReDriveAttempted(stall.ID); err != nil {
		t.Fatal(err)
	}
	if err := h.Reconcile(); err != nil {
		t.Fatal(err)
	}
	items, _ := d.ListAttention([]string{"open"}, 0)
	class := map[string]string{}
	for _, it := range items {
		class[it.SourceKind+":"+it.SourceID] = it.WaitClass
	}
	for key, want := range map[string]string{
		"epic_approval:" + approval.ID: "A",
		"roadmap_hold:" + deploy.ID:    "A",
		"card_decision:" + stall.ID:    "C",
		"epic_clarify:" + clarify.ID:   "D",
		"roadmap_hold:" + paused.ID:    "D",
	} {
		if got, ok := class[key]; !ok || got != want {
			t.Errorf("%s: class %q (open=%v), want %q — all: %v", key, got, ok, want, class)
		}
	}
}
