package handlers

// D-015 (REQ-03-037): a running/queued epic with no progress and no live session is a dead
// stall; a paused epic or a planning epic is not judged by this watchdog.

import (
	"path/filepath"
	"testing"

	"claude-remote/config"
	"claude-remote/db"
)

func TestFixed_D015_DeadStallJudgement(t *testing.T) {
	for _, c := range []struct {
		name, status string
		paused, want bool
	}{
		{"running, no session", "running", false, true},
		{"queued, no session", "queued", false, true},
		{"running but paused", "running", true, false},
		{"planning (other sweep)", "planning", false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			database, err := db.New(filepath.Join(t.TempDir(), "test.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { database.Close() })
			epic, _ := database.CreateEpic("test", "dir", nil)
			if err := database.UpdateEpicStatus(epic.ID, c.status); err != nil {
				t.Fatal(err)
			}
			if c.paused {
				if err := database.SetEpicPaused(epic.ID, true); err != nil {
					t.Fatal(err)
				}
			}
			epic, _ = database.GetEpic(epic.ID)
			// stallAfter 0 and DeadStallAfterSeconds 0: any age counts as "no progress for the set time"
			h := &ExecPipelineHandler{db: database, cfg: &config.Config{OpenExec: config.OpenExecConfig{EnableDeadStallWatchdog: true}}}
			if got, _ := h.IsDeadStall(epic); got != c.want {
				t.Errorf("IsDeadStall = %v, want %v", got, c.want)
			}
		})
	}
}
