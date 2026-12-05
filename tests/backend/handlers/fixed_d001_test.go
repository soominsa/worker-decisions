package handlers

// D-001 (REQ-01-016): a message sent while the session's turn runs is queued, not run.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"claude-remote/claude"
	"claude-remote/config"
	"claude-remote/db"
	"claude-remote/models"
	"claude-remote/workspace"
)

func TestFixed_D001_RunningTurnQueuesMessage(t *testing.T) {
	database, err := db.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	running := map[string]bool{}
	var started []string
	h := &QueueHandler{
		db:       database,
		resolver: workspace.NewResolver([]config.Workspace{{Name: "projects", Path: t.TempDir()}}),
		getProcessState: func(sid string) *claude.ProcessInfo {
			if running[sid] {
				return &claude.ProcessInfo{SessionID: sid, State: claude.StateRunning, StartedAt: time.Now()}
			}
			return nil
		},
		startTurn: func(_ *models.Session, _, msg string) error { started = append(started, msg); return nil },
	}
	sess, err := database.CreateSession("projects/p", "s")
	if err != nil {
		t.Fatal(err)
	}
	running[sess.ID] = true

	body, _ := json.Marshal(map[string]string{"session_id": sess.ID, "content": "기다려"})
	w := httptest.NewRecorder()
	h.HandleCollection(w, httptest.NewRequest(http.MethodPost, "/api/queue", bytes.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("enqueue status %d: %s", w.Code, w.Body.String())
	}
	if len(started) != 0 {
		t.Fatalf("turn started while one runs: %v", started)
	}
	if q, _ := database.GetQueuedMessages(sess.ID); len(q) != 1 {
		t.Fatalf("queued = %d, want 1", len(q))
	}
}
