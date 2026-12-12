package handlers_test

// D-048 (REQ-07-164): [보내기] puts the trimmed prompt in the session's send queue (a turn
// starts at once when idle, waits when busy), unarchives an archived session first, and
// refuses the control session itself (400) or an unknown session (404) without sending.

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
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

type fixedD048Provider struct {
	mu      sync.Mutex
	msgs    []string
	release chan struct{}
}

func (p *fixedD048Provider) Execute(ctx context.Context, _, message, _, _ string, onEvent func(ai.OutputEvent)) (string, error) {
	p.mu.Lock()
	p.msgs = append(p.msgs, message)
	p.mu.Unlock()
	if message == "HOLD" {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-p.release:
		}
	}
	onEvent(ai.OutputEvent{Type: "assistant_text", Content: "ok"})
	return "", nil
}

func (p *fixedD048Provider) seen() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.msgs...)
}

func TestFixed_D048_SendQueuesAndUnarchives(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "p"), 0o755)
	resolver := workspace.NewResolver([]config.Workspace{{Name: "projects", Path: root}})
	p := &fixedD048Provider{release: make(chan struct{})}
	pm := claude.NewProcessManager(func(string) ai.StreamProvider { return p }, nil, d, resolver, nil)
	q := handlers.NewQueueHandler(d, pm, resolver, ai.NewProviderManager("claude"), nil)
	control, _ := d.CreateSession("projects/worker", "관제")
	h := handlers.NewControlBoardHandler(d, handlers.NewExecPipelineHandler(d, nil, nil, nil, "", nil, nil, &config.Config{}, nil), q, func() string { return control.ID }, time.UTC, nil)
	send := func(body any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/control-board/send", bytes.NewReader(raw)))
		return rec
	}
	idle := func(sid string) {
		for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			if st := pm.GetProcessState(sid); st == nil || st.State != claude.StateRunning {
				return
			}
		}
		t.Fatalf("session %s still running", sid)
	}
	waitSeen := func(msg string) {
		for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			for _, m := range p.seen() {
				if strings.Contains(m, msg) {
					return
				}
			}
		}
		t.Fatalf("model never got %q (got %q)", msg, p.seen())
	}

	s, _ := d.CreateSession("projects/p", "대상")
	d.UpdateSessionAIProvider(s.ID, "claude")
	if rec := send(map[string]any{"session_id": s.ID, "prompt": " 이어서 해 줘 "}); rec.Code != http.StatusOK {
		t.Fatalf("idle send = %d %s", rec.Code, rec.Body)
	}
	waitSeen("이어서 해 줘")
	idle(s.ID)

	busy, _ := d.CreateSession("projects/p", "바쁨")
	d.UpdateSessionAIProvider(busy.ID, "claude")
	if err := pm.StartProcess(busy.ID, filepath.Join(root, "p"), "HOLD", "", "", "claude", ""); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { close(p.release); idle(busy.ID) })
	if rec := send(map[string]any{"session_id": busy.ID, "prompt": "다음 것"}); rec.Code != http.StatusOK {
		t.Fatalf("busy send = %d %s", rec.Code, rec.Body)
	}
	if qd, _ := d.GetQueuedMessages(busy.ID); len(qd) != 1 || qd[0].Content != "다음 것" || qd[0].Status != "queued" {
		t.Errorf("busy send not left queued: %+v", qd)
	}

	arch, _ := d.CreateSession("projects/p", "보관")
	d.UpdateSessionAIProvider(arch.ID, "claude")
	d.UpdateSessionArchived(arch.ID, true)
	if rec := send(map[string]any{"session_id": arch.ID, "prompt": "깨워"}); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"unarchived":true`) {
		t.Fatalf("archived send = %d %s", rec.Code, rec.Body)
	}
	if got, _ := d.GetSession(arch.ID); got.Archived {
		t.Error("session still archived")
	}
	waitSeen("깨워")
	idle(arch.ID)

	n := len(p.seen())
	if rec := send(map[string]any{"session_id": control.ID, "prompt": "p"}); rec.Code != http.StatusBadRequest {
		t.Errorf("control itself = %d, want 400", rec.Code)
	}
	if rec := send(map[string]any{"session_id": "nope", "prompt": "p"}); rec.Code != http.StatusNotFound {
		t.Errorf("unknown session = %d, want 404", rec.Code)
	}
	if qd, _ := d.GetQueuedMessages(control.ID); len(qd) != 0 || len(p.seen()) != n {
		t.Errorf("a refused send was sent or queued")
	}
}
