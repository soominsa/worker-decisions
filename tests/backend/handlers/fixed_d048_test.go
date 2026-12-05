package handlers

// D-048 (REQ-07-164): [보내기] puts the trimmed prompt in the session's send queue (starts at
// once when idle), unarchives an archived session first, and refuses the control session
// itself (400) or an unknown session (404) without sending anything.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"claude-remote/claude"
	"claude-remote/config"
	"claude-remote/db"
	"claude-remote/models"
	"claude-remote/workspace"
)

func TestFixed_D048_SendQueuesAndUnarchives(t *testing.T) {
	d, err := db.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	running := false
	var started []string
	q := &QueueHandler{db: d, resolver: workspace.NewResolver([]config.Workspace{{Name: "projects", Path: t.TempDir()}}),
		getProcessState: func(id string) *claude.ProcessInfo {
			if running {
				return &claude.ProcessInfo{SessionID: id, State: claude.StateRunning, StartedAt: time.Now()}
			}
			return nil
		},
		startTurn: func(_ *models.Session, _ string, msg string) error { started = append(started, msg); return nil }}
	control, _ := d.CreateSession("projects/worker", "관제")
	h := NewControlBoardHandler(d, &ExecPipelineHandler{db: d, cfg: &config.Config{}}, q, func() string { return control.ID }, time.UTC, nil)
	send := func(body any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/control-board/send", bytes.NewReader(raw)))
		return rec
	}
	s, _ := d.CreateSession("projects/p", "대상")
	d.UpdateSessionAIProvider(s.ID, "claude")
	if rec := send(map[string]any{"session_id": s.ID, "prompt": " 이어서 해 줘 "}); rec.Code != http.StatusOK || len(started) != 1 || started[0] != "이어서 해 줘" {
		t.Fatalf("idle send = %d, started %q", rec.Code, started)
	}
	running = true
	if rec := send(map[string]any{"session_id": s.ID, "prompt": "다음 것"}); rec.Code != http.StatusOK || len(started) != 1 {
		t.Fatalf("busy send = %d, started %q", rec.Code, started)
	}
	if qd, _ := d.GetQueuedMessages(s.ID); len(qd) != 1 || qd[0].Content != "다음 것" {
		t.Errorf("busy send not queued: %+v", qd)
	}
	running = false
	arch, _ := d.CreateSession("projects/p", "보관")
	d.UpdateSessionAIProvider(arch.ID, "claude")
	d.UpdateSessionArchived(arch.ID, true)
	if rec := send(map[string]any{"session_id": arch.ID, "prompt": "깨워"}); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"unarchived":true`) {
		t.Fatalf("archived send = %d %s", rec.Code, rec.Body)
	}
	if got, _ := d.GetSession(arch.ID); got.Archived {
		t.Error("session still archived")
	}
	n := len(started)
	if rec := send(map[string]any{"session_id": control.ID, "prompt": "p"}); rec.Code != http.StatusBadRequest {
		t.Errorf("control itself = %d, want 400", rec.Code)
	}
	if rec := send(map[string]any{"session_id": "nope", "prompt": "p"}); rec.Code != http.StatusNotFound {
		t.Errorf("unknown session = %d, want 404", rec.Code)
	}
	if len(started) != n {
		t.Errorf("a refused send started a turn: %q", started)
	}
}
