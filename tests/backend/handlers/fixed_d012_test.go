package handlers

// D-012 (REQ-03-063): a merge-conflict question marked [CONFLICT_KEEP_BOTH] with every item
// recommended goes to dev_lead only when merge_conflict_keep_both is approved; unmarked or
// [CONFLICT_CHOOSE] questions stay with the human.

import (
	"strings"
	"testing"

	"claude-remote/models"
)

func TestFixed_D012_KeepBothConflictGoesToDevLeadOnlyWhenApproved(t *testing.T) {
	keepBoth := "충돌 파일 a.go: 양쪽 함수 모두 유지\n[CONFLICT_KEEP_BOTH]\n```decisions\n" +
		`{"title":"충돌","items":[{"id":"D1","question":"a.go","options":[{"label":"둘 다 살림"},{"label":"main 쪽"}],"recommend":0}]}` + "\n```"
	card := func(q string) models.KanbanCard {
		return models.KanbanCard{Status: "user_decision", Title: execFixTitleMergeConflict, DecisionQuestion: q}
	}
	if !isConflictDecision(card(keepBoth), nil, false) {
		t.Error("keep-both without approval must stay the human's")
	}
	if isConflictDecision(card(keepBoth), nil, true) {
		t.Error("approved keep-both with full recommendations must go to dev_lead")
	}
	choose := strings.Replace(keepBoth, "[CONFLICT_KEEP_BOTH]", "[CONFLICT_CHOOSE]", 1)
	if !isConflictDecision(card(choose), nil, true) {
		t.Error("[CONFLICT_CHOOSE] must stay the human's even when keep-both is approved")
	}
	unmarked := strings.Replace(keepBoth, "[CONFLICT_KEEP_BOTH]", "", 1)
	if !isConflictDecision(card(unmarked), nil, true) {
		t.Error("an unmarked conflict question must stay the human's")
	}
}
