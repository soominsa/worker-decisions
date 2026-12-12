package handlers_test

// D-060 (REQ-07-174): an open todo carrying a decisions card opens a todo_decision item
// (title '결정 대기: …', body = the card); answering sends the answer to the todo's session,
// closes the todo and the item.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/models"
)

func TestFixed_D060_DecisionTodoCardAndAnswer(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	card := `{"title":"비용 상한","items":[{"id":"M1","question":"하루 상한을 둘까","options":[{"label":"둔다"},{"label":"안 둔다"}],"recommend":0,"reason":"r"}]}`
	h := handlers.NewTodoHandler(d, time.UTC, nil, nil)
	var sent []string
	h.SetDecisionSender(func(sid, prompt string) error { sent = append(sent, sid+"|"+prompt); return nil })
	req := func(method, path string, body any) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		json.NewEncoder(&buf).Encode(body)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, path, &buf))
		return rec
	}
	items := func() []models.AttentionItem {
		if err := handlers.NewAttentionHandler(d, nil, nil, nil).Reconcile(); err != nil {
			t.Fatal(err)
		}
		var out []models.AttentionItem
		all, _ := d.ListAttention([]string{"open"}, 0)
		for _, it := range all {
			if it.SourceKind == "todo_decision" {
				out = append(out, it)
			}
		}
		return out
	}
	s, _ := d.CreateSession("projects/worker", "비용 논의")
	rec := req(http.MethodPost, "/api/todos/ledger", map[string]any{"session_id": s.ID, "title": "비용 상한 결정 대기", "decisions": card})
	if rec.Code != http.StatusCreated {
		t.Fatalf("ledger = %d %s", rec.Code, rec.Body)
	}
	var td models.Todo
	json.Unmarshal(rec.Body.Bytes(), &td)
	open := items()
	if len(open) != 1 || open[0].Title != "결정 대기: 비용 상한 결정 대기" || open[0].Detail != "```decisions\n"+card+"\n```" {
		t.Fatalf("todo_decision items = %+v", open)
	}
	if rec := req(http.MethodPost, "/api/todos/"+td.ID+"/decide", map[string]any{"answer": "하루 상한을 둘까 → 둔다"}); rec.Code != http.StatusOK {
		t.Fatalf("decide = %d %s", rec.Code, rec.Body)
	}
	if len(sent) != 1 || !strings.HasPrefix(sent[0], s.ID+"|") || !strings.Contains(sent[0], "둔다") {
		t.Fatalf("sent = %q", sent)
	}
	if got, _ := d.GetTodo(td.ID); got.Status != "done" {
		t.Errorf("todo status %q, want done", got.Status)
	}
	if len(items()) != 0 {
		t.Error("answered card still open")
	}
}
