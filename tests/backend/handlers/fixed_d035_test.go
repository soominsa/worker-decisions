package handlers_test

// D-035 (REQ-07-170): with human_wait_overdue_inspection approved, an open A wait over 24h and
// an open D wait over 12h each get an inspection talk; an A wait under 24h does not.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"claude-remote/activity"
	"claude-remote/ai"
	"claude-remote/claude"
	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/workspace"
)

type fixedD035Provider struct{}

func (fixedD035Provider) Execute(_ context.Context, _, _, _, _ string, onEvent func(ai.OutputEvent)) (string, error) {
	onEvent(ai.OutputEvent{Type: "assistant_text", Content: "점검 중"})
	return "", nil
}

func TestFixed_D035_OverdueHumanWaitsGetInspection(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "p"), 0o755)
	resolver := workspace.NewResolver([]config.Workspace{{Name: "projects", Path: root}})
	pm := claude.NewProcessManager(func(string) ai.StreamProvider { return fixedD035Provider{} }, nil, d, resolver, nil)
	cfg := &config.Config{OpenExec: config.OpenExecConfig{HumanWaitAutoKinds: []string{"human_wait_overdue_inspection"}}}
	h := handlers.NewExecPipelineHandler(d, pm, resolver, nil, "", nil, activity.NewLogger(d, nil), cfg, ai.NewProviderManager("claude"))

	mk := func(title, status string, age time.Duration) {
		e, _ := d.CreateEpic("projects/p", title, nil)
		d.SetEpicTitle(e.ID, title)
		d.TransitionEpic(e.ID, "", status, "test")
		handlers.NewAttentionHandler(d, nil, nil, nil).Reconcile()
		if _, err := d.ExecForTest(`UPDATE attention_items SET created_at = ? WHERE source_id = ?`, time.Now().Add(-age).UTC().Format(time.RFC3339Nano), e.ID); err != nil {
			t.Fatal(err)
		}
	}
	mk("승인오래A", "awaiting_approval", 25*time.Hour) // A, over 24h
	mk("승인최근A", "awaiting_approval", 23*time.Hour) // A, under 24h
	mk("질문오래D", "clarifying", 13*time.Hour)        // D, over 12h

	h.SweepOverdueHumanWaits()

	sessions, err := d.GetSessionsByProject("projects/p")
	if err != nil {
		t.Fatal(err)
	}
	opened := map[string]bool{}
	for _, s := range sessions {
		if strings.HasPrefix(s.Title, "자가개선 점검: 사람 대기 상한") {
			for _, k := range []string{"승인오래A", "승인최근A", "질문오래D"} {
				if strings.Contains(s.Title, k) {
					opened[k] = true
				}
			}
		}
	}
	if !opened["승인오래A"] || !opened["질문오래D"] || opened["승인최근A"] {
		t.Errorf("inspection talks opened for %v, want 승인오래A and 질문오래D only", opened)
	}
	for _, s := range sessions {
		for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			if st := pm.GetProcessState(s.ID); st == nil || st.State != claude.StateRunning {
				break
			}
		}
	}
}
