package handlers_test

// D-015 (REQ-03-037): a running/queued epic with no progress for the set time and no live
// session is a dead stall; a paused or a planning epic is not judged by this watchdog.

import (
	"path/filepath"
	"testing"
	"time"

	"claude-remote/config"
	"claude-remote/db"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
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
			d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { d.Close() })
			cfg := &config.Config{OpenExec: config.OpenExecConfig{EnableDeadStallWatchdog: true, DeadStallAfterSeconds: 60}}
			exec := handlers.NewExecPipelineHandler(d, nil, nil, nil, "", nil, nil, cfg, nil)
			epic, _ := d.CreateEpic("test", "dir", nil)
			d.TransitionEpic(epic.ID, "", c.status, "test")
			if c.paused {
				d.SetEpicPause(epic.ID, db.PauseManual)
			}
			fresh, _ := d.GetEpic(epic.ID)
			if got, _ := exec.IsDeadStall(fresh); got {
				t.Fatalf("an epic touched just now is dead-stalled")
			}
			// no progress for longer than the set time (60s)
			if _, err := d.ExecForTest(`UPDATE epics SET updated_at = ? WHERE id = ?`, time.Now().Add(-10*time.Minute).UTC().Format(time.RFC3339), epic.ID); err != nil {
				t.Fatal(err)
			}
			stale, _ := d.GetEpic(epic.ID)
			if got, _ := exec.IsDeadStall(stale); got != c.want {
				t.Errorf("IsDeadStall = %v, want %v", got, c.want)
			}
		})
	}
}
