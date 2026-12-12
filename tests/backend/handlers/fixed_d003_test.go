package handlers_test

// D-003 (REQ-01-037): chat entry paths — the HTTP Chat API and the send queue — send the one
// ChatTurnSystemPrompt assembly to the model.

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

type fixedD003Provider struct {
	mu      sync.Mutex
	prompts map[string]string // message → system prompt
}

func (p *fixedD003Provider) Execute(_ context.Context, _, message, _, systemPrompt string, onEvent func(ai.OutputEvent)) (string, error) {
	p.mu.Lock()
	p.prompts[message] = systemPrompt
	p.mu.Unlock()
	onEvent(ai.OutputEvent{Type: "assistant_text", Content: "ok"})
	return "", nil
}

func TestFixed_D003_ChatEntriesShareSystemPrompt(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "p"), 0o755)
	resolver := workspace.NewResolver([]config.Workspace{{Name: "projects", Path: root}})
	p := &fixedD003Provider{prompts: map[string]string{}}
	pm := claude.NewProcessManager(func(string) ai.StreamProvider { return p }, nil, d, resolver, nil)
	pmgr := ai.NewProviderManager("claude")
	chatAPI := handlers.NewChatAPIHandler(d, pm, resolver, nil, pmgr, &config.Config{})
	queue := handlers.NewQueueHandler(d, pm, resolver, pmgr, nil)
	post := func(h http.HandlerFunc, path string, body any) {
		var buf bytes.Buffer
		json.NewEncoder(&buf).Encode(body)
		rec := httptest.NewRecorder()
		h(rec, httptest.NewRequest(http.MethodPost, path, &buf))
		if rec.Code >= 300 {
			t.Fatalf("POST %s = %d %s", path, rec.Code, rec.Body)
		}
	}
	// one turn at a time: a turn's prompt also notes other busy sessions
	wait := func(sid, msg string) string {
		for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			p.mu.Lock()
			got, seen := p.prompts[msg]
			p.mu.Unlock()
			if st := pm.GetProcessState(sid); seen && (st == nil || st.State != claude.StateRunning) {
				return got
			}
		}
		t.Fatalf("turn %q never finished", msg)
		return ""
	}

	viaAPI, _ := d.CreateSession("projects/p", "api")
	viaQueue, _ := d.CreateSession("projects/p", "queue")
	for _, s := range []string{viaAPI.ID, viaQueue.ID} {
		d.UpdateSessionAIProvider(s, "claude")
	}
	wantAPI := handlers.ChatTurnSystemPrompt(d, nil, resolver, pm, viaAPI, "질문A")
	wantQueue := handlers.ChatTurnSystemPrompt(d, nil, resolver, pm, viaQueue, "질문B")
	if wantAPI == "" {
		t.Fatal("empty chat system prompt")
	}
	no := false
	post(chatAPI.Handle, "/api/v1/chat", map[string]any{"session_id": viaAPI.ID, "message": "질문A", "sync": &no})
	if got := wait(viaAPI.ID, "질문A"); got != wantAPI {
		t.Errorf("HTTP Chat API sent a different system prompt")
	}
	post(queue.HandleCollection, "/api/queue", map[string]any{"session_id": viaQueue.ID, "content": "질문B"})
	if got := wait(viaQueue.ID, "질문B"); got != wantQueue {
		t.Errorf("send queue sent a different system prompt")
	}
}
