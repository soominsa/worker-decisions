package handlers_test

// D-012 (REQ-03-063): a merge-conflict question marked [CONFLICT_KEEP_BOTH] with every item
// recommended goes to dev_lead only when merge_conflict_keep_both is approved; unmarked or
// [CONFLICT_CHOOSE] questions stay with the human.

import (
	"path/filepath"
	"strings"
	"testing"

	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/models"
)

func TestFixed_D012_KeepBothConflictGoesToDevLeadOnlyWhenApproved(t *testing.T) {
	keepBoth := "충돌 파일 a.go: 양쪽 함수 모두 유지\n[CONFLICT_KEEP_BOTH]\n```decisions\n" +
		`{"title":"충돌","items":[{"id":"D1","question":"a.go","options":[{"label":"둘 다 살림"},{"label":"main 쪽"}],"recommend":0}]}` + "\n```"
	for _, c := range []struct {
		name     string
		q        string
		approved bool
		human    bool
	}{
		{"keep-both, not approved", keepBoth, false, true},
		{"keep-both, approved", keepBoth, true, false},
		{"choose, approved", strings.Replace(keepBoth, "[CONFLICT_KEEP_BOTH]", "[CONFLICT_CHOOSE]", 1), true, true},
		{"unmarked, approved", strings.Replace(keepBoth, "[CONFLICT_KEEP_BOTH]", "", 1), true, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { d.Close() })
			kinds := []string{}
			if c.approved {
				kinds = []string{"merge_conflict_keep_both"}
			}
			exec := handlers.NewExecPipelineHandler(d, nil, nil, nil, "", nil, nil,
				&config.Config{OpenExec: config.OpenExecConfig{HumanWaitAutoKinds: kinds}}, nil)
			epic, _ := d.CreateEpic("ws/p", "e", nil)
			d.TransitionEpic(epic.ID, "", "running", "test")
			card, _ := d.CreateEpicCard(&models.KanbanCard{ProjectName: "ws/p", Title: "머지 충돌 해소", Spec: "s", EpicID: epic.ID})
			d.UpdateKanbanCardStatus(card.ID, "user_decision", c.q, "")
			// the conflict question is the card's second (not its plan-approval) question
			d.ExecForTest(`UPDATE kanban_cards SET decision_seq = 2 WHERE id = ?`, card.ID)
			got, _ := d.GetKanbanCard(card.ID)
			if human, why := exec.CardNeedsHuman(*got); human != c.human {
				t.Errorf("needs human = %v (%s), want %v", human, why, c.human)
			}
		})
	}
}
