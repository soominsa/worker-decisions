package handlers

// D-023 (REQ-05-083): low bugs never lead their own fix epic; up to 5 of them (oldest first,
// same source) go into one batch fix epic, one batch at a time per project.

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/models"
	"claude-remote/workspace"
)

func TestFixed_D023_LowBugsOneBatchOfFive(t *testing.T) {
	database, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{}
	cfg.OpenExec.EnableBugAutoFix = true
	h := &ExecPipelineHandler{db: database, cfg: cfg, resolver: workspace.NewResolver([]config.Workspace{{Name: "projects", Path: t.TempDir()}})}
	t.Cleanup(func() {
		// background fix pipelines (no turn runner: they fail fast) must end before the DB closes
		for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			busy := h.bgRunning.Load() > 0
			h.pipelineRunning.Range(func(any, any) bool { busy = true; return false })
			if !busy {
				break
			}
		}
		database.Close()
	})
	mk := func(title, sev, affected string) *models.Bug {
		b, err := database.CreateBug(models.Bug{Title: title, Source: "manual", Severity: sev, ProjectName: "projects/alpha", Affected: affected})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	var lows []*models.Bug
	for i := 0; i < 7; i++ {
		b := mk(fmt.Sprintf("low %d", i), "low", fmt.Sprintf("backend/l%d.go", i))
		// distinct ages: rows made in one second would tie on created_at
		if _, err := database.ExecForTest(`UPDATE bugs SET created_at = ? WHERE id = ?`, time.Now().Add(time.Duration(i-10)*time.Hour).Format(time.RFC3339), b.ID); err != nil {
			t.Fatal(err)
		}
		lows = append(lows, b)
	}
	med := mk("medium one", "medium", "backend/m.go")

	h.sweepBugAutoFix()

	fix := func(id string) string { b, _ := database.GetBug(id); return b.FixEpicID }
	if fix(med.ID) == "" {
		t.Fatal("the medium bug was not dispatched")
	}
	byEpic := map[string]int{}
	for _, b := range lows {
		if id := fix(b.ID); id != "" {
			if id == fix(med.ID) {
				t.Errorf("low bug %s joined the medium bug's epic", b.Title)
			}
			byEpic[id]++
		}
	}
	if len(byEpic) != 1 {
		t.Fatalf("low bugs went to %d epics, want one batch: %v", len(byEpic), byEpic)
	}
	for _, n := range byEpic {
		if n != 5 {
			t.Errorf("batch size %d, want 5", n)
		}
	}
	for _, b := range lows[:5] {
		if fix(b.ID) == "" {
			t.Errorf("oldest low bug %s not in the batch", b.Title)
		}
	}
}
