package handlers_test

// D-053 (REQ-07-140): a session registers a todo through the ledger API in the session's
// project; with a plan it is a plan item, without one a chat item; an unknown wait epic is
// refused.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/models"
)

func TestFixed_D053_LedgerRegistersPlanOrChatTodo(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	h := handlers.NewTodoHandler(d, time.UTC, nil, nil)
	sess, _ := d.CreateSession("projects/app", "세션")
	post := func(body map[string]any) (*httptest.ResponseRecorder, models.Todo) {
		var buf bytes.Buffer
		json.NewEncoder(&buf).Encode(body)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/todos/ledger", &buf))
		var td models.Todo
		json.Unmarshal(rec.Body.Bytes(), &td)
		return rec, td
	}
	rec, plan := post(map[string]any{"session_id": sess.ID, "title": "13B 발주", "plan": "plans/79.md#14.4", "key": "13B"})
	if rec.Code != http.StatusCreated || plan.Source != "plan" || plan.ProjectName != "projects/app" || plan.SessionID != sess.ID {
		t.Fatalf("plan item = %d %+v", rec.Code, plan)
	}
	rec, chat := post(map[string]any{"session_id": sess.ID, "title": "확인할 것"})
	if rec.Code != http.StatusCreated || chat.Source != "chat" {
		t.Fatalf("chat item = %d %+v", rec.Code, chat)
	}
	if rec, _ := post(map[string]any{"session_id": sess.ID, "title": "x", "wait_epic": "deadbeef"}); rec.Code < 400 {
		t.Errorf("unknown wait epic accepted: %d", rec.Code)
	}
}
