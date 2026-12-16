package handlers_test

// D-011 (REQ-03-008): an answer to a card whose epic has ended is refused and the card is
// not resumed. Only the rule is pinned — not the status code or message (Sam 2026-12-16 DL7).

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/models"
	"claude-remote/workspace"
)

func TestFixed_D011_TerminalEpicCardNotResumed(t *testing.T) {
	for _, st := range []string{"done", "failed", "abandoned"} {
		t.Run(st, func(t *testing.T) {
			d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { d.Close() })
			k := handlers.NewKanbanHandler(d, nil, workspace.NewResolver([]config.Workspace{{Name: "projects", Path: t.TempDir()}}), &config.Config{}, nil)
			epic, _ := d.CreateEpic("projects/alpha", "dir", nil)
			card, _ := d.CreateEpicCard(&models.KanbanCard{ProjectName: "projects/alpha", Title: "A", Spec: "s", EpicID: epic.ID, Role: "backend"})
			sess, _ := d.CreateSession("projects/alpha", "📋 A")
			d.SetKanbanCardSession(card.ID, sess.ID)
			d.UpdateKanbanCardStatus(card.ID, "user_decision", "q", "")
			if st == "done" { // a done epic carries its landing SHAs (main 12-13, plans/97 5단계)
				d.MarkEpicDoneWithLandingSHAs(epic.ID, "", "test", "m", "b")
			} else {
				d.TransitionEpic(epic.ID, "", st, "test")
			}

			rec := httptest.NewRecorder()
			k.HandleItem(rec, httptest.NewRequest(http.MethodPost, "/api/kanban/"+card.ID+"/answer", strings.NewReader(`{"message":"go"}`)))
			if rec.Code < http.StatusBadRequest {
				t.Fatalf("answer = %d %s, want it refused", rec.Code, rec.Body)
			}
			if got, _ := d.GetKanbanCard(card.ID); got.Status != "user_decision" {
				t.Errorf("card moved to %q, want it left in user_decision", got.Status)
			}
			if msgs, _ := d.GetMessagesBySession(sess.ID); len(msgs) != 0 {
				t.Errorf("the answer reached the card session: %d messages", len(msgs))
			}
		})
	}
}
