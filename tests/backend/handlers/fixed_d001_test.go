package handlers_test

// D-001 (REQ-01-016): a message sent while the session's turn runs is queued, not run.

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"claude-remote/ai"
	"claude-remote/claude"
	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/workspace"
)

type fixedD001Provider struct {
	mu      sync.Mutex
	runs    int
	release chan struct{}
}

func (p *fixedD001Provider) Execute(ctx context.Context, _, _, _, _ string, onEvent func(ai.OutputEvent)) (string, error) {
	p.mu.Lock()
	p.runs++
	p.mu.Unlock()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-p.release:
	}
	onEvent(ai.OutputEvent{Type: "assistant_text", Content: "ok"})
	return "", nil
}

func TestFixed_D001_RunningTurnQueuesMessage(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "p"), 0o755)
	resolver := workspace.NewResolver([]config.Workspace{{Name: "projects", Path: root}})
	p := &fixedD001Provider{release: make(chan struct{})}
	pm := claude.NewProcessManager(func(string) ai.StreamProvider { return p }, nil, d, resolver, nil)
	q := handlers.NewQueueHandler(d, pm, resolver, ai.NewProviderManager("claude"), nil)
	sess, _ := d.CreateSession("projects/p", "s")
	if err := pm.StartProcess(sess.ID, filepath.Join(root, "p"), "첫째", "", "", "claude", ""); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		close(p.release)
		for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			if st := pm.GetProcessState(sess.ID); st == nil || st.State != claude.StateRunning {
				return
			}
		}
	})

	running := func() int { p.mu.Lock(); defer p.mu.Unlock(); return p.runs }
	for end := time.Now().Add(10 * time.Second); running() == 0 && time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
	}
	if running() != 1 {
		t.Fatal("the first turn never reached the model")
	}

	body, _ := json.Marshal(map[string]string{"session_id": sess.ID, "content": "기다려"})
	w := httptest.NewRecorder()
	q.HandleCollection(w, httptest.NewRequest(http.MethodPost, "/api/queue", bytes.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("enqueue status %d: %s", w.Code, w.Body.String())
	}
	if queued, _ := d.GetQueuedMessages(sess.ID); len(queued) != 1 || queued[0].Status != "queued" {
		t.Fatalf("queue = %+v, want one queued message", queued)
	}
	if runs := running(); runs != 1 {
		t.Errorf("model runs = %d, want 1 (the queued message did not start a turn)", runs)
	}
}
