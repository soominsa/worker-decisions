package handlers

// D-018 (REQ-04-002): a failed pre-merge build goes to the human; a check cut by the time
// budget is retried (not a failure) and goes to the human only past 3 cuts.

import (
	"path/filepath"
	"testing"

	"claude-remote/config"
	"claude-remote/db/dbtest"
)

func TestFixed_D018_PreMergeBudgetCutRetriesThenEscalates(t *testing.T) {
	database, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	h := &ExecPipelineHandler{db: database, cfg: &config.Config{}}
	mk := func() string {
		e, _ := database.CreateEpic("projects/p", "dir", nil)
		database.TransitionEpic(e.ID, "", "awaiting_merge", "test")
		return e.ID
	}
	needsHuman := func(id string) bool { e, _ := database.GetEpic(id); return e.MergeNeedsHuman }

	cut := mk()
	report := "린트 실패:\n(종료 에러: signal: killed)\n\n" + premergeBudgetMark
	for i := 0; i < 3; i++ {
		e, _ := database.GetEpic(cut)
		h.escalatePreMergeFailure(e, "T2", report)
		if needsHuman(cut) {
			t.Fatalf("budget cut %d went to the human", i+1)
		}
	}
	e, _ := database.GetEpic(cut)
	h.escalatePreMergeFailure(e, "T2", report)
	if !needsHuman(cut) {
		t.Error("the 4th budget cut must go to the human")
	}

	fail := mk()
	e, _ = database.GetEpic(fail)
	h.escalatePreMergeFailure(e, "T2", "빌드 실패:\nbackend/a.go:3: undefined: x")
	if !needsHuman(fail) {
		t.Error("a real build failure must go to the human at once")
	}
}
