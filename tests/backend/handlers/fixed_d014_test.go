package handlers

// D-014 (REQ-03-016): a malformed or empty dev_lead verdict is re-asked once; if it is still
// broken, the card proceeds on the default direction.

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"claude-remote/ai"
	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/models"
	"claude-remote/workspace"
)

type fixedD014Resumer struct {
	mu    sync.Mutex
	calls []string
}

func (r *fixedD014Resumer) ResumeCardWithMessage(_ *models.KanbanCard, msg string) error {
	r.mu.Lock()
	r.calls = append(r.calls, msg)
	r.mu.Unlock()
	return nil
}

func TestFixed_D014_BrokenVerdictReaskedThenDefault(t *testing.T) {
	for _, c := range []struct {
		name   string
		script []string
	}{
		{"형식 오류 두 번", []string{"블록 없음", "여전히 없음"}},
		{"빈 결정문 두 번", []string{"```json\n{\"action\":\"accept\",\"message\":\"\",\"reason\":\"\"}\n```", "```json\n{\"action\":\"accept\",\"message\":\" \",\"reason\":\"\"}\n```"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			database, err := dbtest.Open(t, filepath.Join(dir, "test.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { database.Close() })
			var mu sync.Mutex
			turns := 0
			resumer := &fixedD014Resumer{}
			h := &ExecPipelineHandler{db: database, cfg: &config.Config{}, kanban: resumer,
				resolver:    workspace.NewResolver([]config.Workspace{{Name: "projects", Path: dir}}),
				providerMgr: ai.NewProviderManager("claude"),
				runTurn: func(context.Context, string, string, string, string, string, string, string) (string, string, error) {
					mu.Lock()
					defer mu.Unlock()
					out := "추가 응답 없음"
					if turns < len(c.script) {
						out = c.script[turns]
					}
					turns++
					return out, "cli", nil
				}}
			epic, _ := database.CreateEpic("projects/alpha", "판정", nil)
			database.TransitionEpic(epic.ID, "", "running", "test")
			card, _ := database.CreateEpicCard(&models.KanbanCard{ProjectName: "projects/alpha", Title: "작업", Spec: "spec", EpicID: epic.ID})
			database.UpdateKanbanCardStatus(card.ID, "user_decision", "어느 쪽으로 할까요?", "")
			card, _ = database.GetKanbanCard(card.ID)

			h.decideCard(card)
			if turns != 2 {
				t.Fatalf("dev_lead turns = %d, want 2 (one re-ask)", turns)
			}
			if len(resumer.calls) != 1 || !strings.Contains(resumer.calls[0], "최선의 판단으로 진행") {
				t.Fatalf("resume calls = %v, want one default-direction directive", resumer.calls)
			}
		})
	}
}
