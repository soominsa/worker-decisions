package handlers

// D-003 (REQ-01-037): chat entry paths (the shared chat start used by the HTTP Chat API and
// the memo submit) send the one ChatTurnSystemPrompt assembly to the model.

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"claude-remote/ai"
	"claude-remote/claude"
	"claude-remote/config"
	"claude-remote/db"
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
	database, err := db.New(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "p"), 0o755); err != nil {
		t.Fatal(err)
	}
	resolver := workspace.NewResolver([]config.Workspace{{Name: "projects", Path: root}})
	p := &fixedD003Provider{prompts: map[string]string{}}
	pm := claude.NewProcessManager(func(string) ai.StreamProvider { return p }, nil, database, resolver, nil)
	path := filepath.Join(root, "p")

	shared, _ := database.CreateSession("projects/p", "shared")
	memo, _ := database.CreateSession("projects/p", "memo")
	wantShared := ChatTurnSystemPrompt(database, nil, resolver, pm, shared, "질문A")
	wantMemo := ChatTurnSystemPrompt(database, nil, resolver, pm, memo, "질문B")
	if wantShared == "" {
		t.Fatal("empty chat system prompt")
	}

	// one turn at a time (a turn's prompt also notes other busy sessions)
	wait := func(sid, msg string) {
		deadline := time.Now().Add(20 * time.Second)
		for time.Now().Before(deadline) {
			p.mu.Lock()
			_, seen := p.prompts[msg]
			p.mu.Unlock()
			if st := pm.GetProcessState(sid); seen && (st == nil || st.State != claude.StateRunning) {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("turn %q never finished", msg)
	}
	if err := startChatTurn(database, nil, pm, resolver, shared, path, "질문A"); err != nil {
		t.Fatal(err)
	}
	wait(shared.ID, "질문A")
	if err := NewAnnotationsHandler(database, pm, resolver, ai.NewProviderManager("claude")).startTurnFn()(memo, path, "질문B"); err != nil {
		t.Fatal(err)
	}
	wait(memo.ID, "질문B")
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.prompts["질문A"] != wantShared {
		t.Errorf("shared chat start sent a different system prompt")
	}
	if p.prompts["질문B"] != wantMemo {
		t.Errorf("memo submit sent a different system prompt")
	}
}
