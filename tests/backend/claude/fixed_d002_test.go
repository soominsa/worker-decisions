package claude_test

// D-002 (REQ-01-034): one live AI run per session — a second start (or resume) is refused.

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"claude-remote/ai"
	"claude-remote/claude"
	"claude-remote/db/dbtest"
)

type fixedD002Provider struct {
	mu      sync.Mutex
	n       int
	started chan struct{}
	release chan struct{}
}

func (p *fixedD002Provider) Execute(ctx context.Context, _, _, _, _ string, onEvent func(ai.OutputEvent)) (string, error) {
	p.mu.Lock()
	p.n++
	p.mu.Unlock()
	p.started <- struct{}{}
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-p.release:
		onEvent(ai.OutputEvent{Type: "assistant_text", Content: "ok"})
		return "cli-1", nil
	}
}

func TestFixed_D002_SecondRunRefusedWhileOneLives(t *testing.T) {
	database, err := dbtest.Open(t, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	p := &fixedD002Provider{started: make(chan struct{}, 4), release: make(chan struct{})}
	pm := claude.NewProcessManager(func(string) ai.StreamProvider { return p }, nil, database, nil, nil)
	sess, err := database.CreateSession("proj", "t")
	if err != nil {
		t.Fatal(err)
	}
	if err := pm.StartProcess(sess.ID, t.TempDir(), "첫째", "", "", "claude", ""); err != nil {
		t.Fatal(err)
	}
	select {
	case <-p.started:
	case <-time.After(10 * time.Second):
		t.Fatal("first run never started")
	}
	if err := pm.StartProcess(sess.ID, t.TempDir(), "둘째", "", "", "claude", ""); err == nil {
		t.Error("second run started while the first is live")
	}
	if err := pm.StartProcess(sess.ID, t.TempDir(), "이어서", "cs-1", "", "claude", ""); err == nil {
		t.Error("resume started a second run")
	}
	p.mu.Lock()
	n := p.n
	p.mu.Unlock()
	if n != 1 {
		t.Errorf("provider runs = %d, want 1", n)
	}
	done := pm.WaitForCompletion(sess.ID)
	close(p.release)
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("first run never finished")
	}
}
