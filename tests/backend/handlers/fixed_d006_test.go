package handlers_test

// D-006 (REQ-02-019): a planner turn runs with every write tool denied.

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

	"claude-remote/activity"
	"claude-remote/ai"
	"claude-remote/claude"
	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/workspace"
)

type fixedD006Provider struct {
	mu     sync.Mutex
	denied map[string][]string // session id → disallowed tools of its turn
}

func (p *fixedD006Provider) Execute(ctx context.Context, _, _, _, _ string, onEvent func(ai.OutputEvent)) (string, error) {
	sid := ""
	for _, kv := range ai.SessionEnvFromContext(ctx) {
		if v, ok := strings.CutPrefix(kv, "WORKER_SESSION_ID="); ok {
			sid = v
		}
	}
	p.mu.Lock()
	p.denied[sid] = ai.DisallowedToolsFromContext(ctx)
	p.mu.Unlock()
	onEvent(ai.OutputEvent{Type: "assistant_text", Content: "계획 없음"})
	return "", nil
}

func TestFixed_D006_PlannerTurnDeniesWriteTools(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "p"), 0o755)
	resolver := workspace.NewResolver([]config.Workspace{{Name: "projects", Path: root}})
	p := &fixedD006Provider{denied: map[string][]string{}}
	pm := claude.NewProcessManager(func(string) ai.StreamProvider { return p }, nil, d, resolver, nil)
	h := handlers.NewExecPipelineHandler(d, pm, resolver, nil, t.TempDir(), nil, activity.NewLogger(d, nil), &config.Config{}, nil)

	var buf bytes.Buffer
	json.NewEncoder(&buf).Encode(map[string]any{"project_name": "projects/p", "direction": "로그를 정리한다"})
	rec := httptest.NewRecorder()
	h.HandleCollection(rec, httptest.NewRequest(http.MethodPost, "/api/epics", &buf))
	if rec.Code >= 300 {
		t.Fatalf("POST /api/epics = %d %s", rec.Code, rec.Body)
	}
	var epic struct {
		ID string `json:"id"`
	}
	json.Unmarshal(rec.Body.Bytes(), &epic)

	var planner string
	var denied []string
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end) && denied == nil; time.Sleep(20 * time.Millisecond) {
		if planner == "" {
			d.QueryRowForTest(`SELECT id FROM sessions WHERE role = 'planner' LIMIT 1`).Scan(&planner)
		}
		p.mu.Lock()
		if got, ok := p.denied[planner]; ok && planner != "" {
			denied = append([]string{}, got...)
		}
		p.mu.Unlock()
	}
	// let the pipeline (which cannot plan from this reply) settle before the DB closes
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		e, err := d.GetEpic(epic.ID)
		if err == nil && (e.Status == "failed" || e.Status == "awaiting_approval" || e.Status == "clarifying") {
			break
		}
	}
	time.Sleep(200 * time.Millisecond) // shortcut: no exported pipeline-idle wait; a short grace for the last write
	d.Close()
	if planner == "" {
		t.Fatal("no planner turn ran")
	}
	have := map[string]bool{}
	for _, x := range denied {
		have[x] = true
	}
	for _, w := range []string{"Write", "Edit", "MultiEdit", "NotebookEdit", "Bash"} {
		if !have[w] {
			t.Errorf("planner turn may use %s (denied=%v)", w, denied)
		}
	}
}
