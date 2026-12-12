package handlers_test

// D-046 (REQ-07-162): GET /api/control-board answers s1..s4 in one call, keeps titles whole,
// and puts a sam-owned non-waiting todo in S1, not in the session's S2 row.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"claude-remote/config"
	"claude-remote/db"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/models"
)

func TestFixed_D046_BoardSectionsInOneCall(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	control, _ := d.CreateSession("projects/worker", "관제")
	h := handlers.NewControlBoardHandler(d, handlers.NewExecPipelineHandler(d, nil, nil, nil, "", nil, nil, &config.Config{}, nil), nil, func() string { return control.ID }, time.UTC, nil)
	long := "아주 긴 세션 제목 — " + strings.Repeat("관제 보드는 제목을 줄이지 않는다 ", 8)
	s, _ := d.CreateSession("projects/p", long)
	if err := d.SetSessionWorkState(s.ID, "active", time.Now()); err != nil {
		t.Fatal(err)
	}
	mine, _ := d.CreateTodo(models.Todo{ProjectName: "projects/p", SessionID: s.ID, Title: "세션이 할 일", DueDate: "2026-11-28", Source: db.TodoSourceChat})
	sam, _ := d.CreateTodo(models.Todo{ProjectName: "projects/p", SessionID: s.ID, Title: "Sam이 머지 확인", DueDate: "2026-11-28", Source: db.TodoSourceChat, Owner: "sam"})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/control-board", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("board %d %s", rec.Code, rec.Body)
	}
	var raw map[string]json.RawMessage
	json.Unmarshal(rec.Body.Bytes(), &raw)
	for _, k := range []string{"s1", "s2", "s3", "s4"} {
		if _, ok := raw[k]; !ok {
			t.Errorf("section %s missing", k)
		}
	}
	var b struct {
		S1 []struct {
			Kind   string `json:"kind"`
			TodoID string `json:"todo_id"`
		} `json:"s1"`
		S2 []struct {
			SessionID string        `json:"session_id"`
			Title     string        `json:"title"`
			Todos     []models.Todo `json:"todos"`
		} `json:"s2"`
	}
	json.Unmarshal(rec.Body.Bytes(), &b)
	var row *struct {
		SessionID string        `json:"session_id"`
		Title     string        `json:"title"`
		Todos     []models.Todo `json:"todos"`
	}
	for i := range b.S2 {
		if b.S2[i].SessionID == s.ID {
			row = &b.S2[i]
		}
	}
	if row == nil || row.Title != long {
		t.Fatalf("S2 row = %+v (title must be whole)", row)
	}
	ids := map[string]bool{}
	for _, td := range row.Todos {
		ids[td.ID] = true
	}
	if !ids[mine.ID] || ids[sam.ID] {
		t.Errorf("S2 todos %v: want the session-owned one only", ids)
	}
	inS1 := false
	for _, it := range b.S1 {
		inS1 = inS1 || (it.Kind == "todo" && it.TodoID == sam.ID)
	}
	if !inS1 {
		t.Error("sam-owned todo not in S1")
	}
}
