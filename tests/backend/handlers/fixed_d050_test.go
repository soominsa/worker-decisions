package handlers_test

// D-050 (REQ-07-021): a card user-decision item pushes once when it opens; an epic approval
// item (which has its own notice) does not.

import (
	"path/filepath"
	"strings"
	"testing"

	"claude-remote/db/dbtest"
	"claude-remote/handlers"
)

func TestFixed_D050_OpenPushOnlyForKindsWithoutOwnNotice(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	var tags []string
	h := handlers.NewAttentionHandler(d, nil, nil, func(_, _, _, tag string) { tags = append(tags, tag) })
	card, _ := d.CreateKanbanCard("ws/p", "보드 카드", "s", nil, "")
	d.UpdateKanbanCardStatus(card.ID, "user_decision", "q", "")
	epic, _ := d.CreateEpic("ws/p", "승인 대기", nil)
	d.TransitionEpic(epic.ID, "", "awaiting_approval", "test")
	h.Reconcile()
	h.Reconcile() // still open: no second push
	if len(tags) != 1 || !strings.HasPrefix(tags[0], "attention:") {
		t.Fatalf("pushes = %v, want exactly one attention push (the card)", tags)
	}
}
