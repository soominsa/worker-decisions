package claude

// D-054 (REQ-07-141): a chat turn's prompt carries the session's open todos, at most 10
// lines oldest first plus a "그 밖에 N개" line; a delegation session gets none.

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"claude-remote/db"
	"claude-remote/models"
)

func TestFixed_D054_OpenTodosInTurnPromptCapped(t *testing.T) {
	d, err := db.New(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	mk := func(sid string, n int) {
		for i := 0; i < n; i++ {
			if _, err := d.CreateTodo(models.Todo{ProjectName: "projects/app", Title: fmt.Sprintf("item-%02d", i), DueDate: "2026-11-24", SessionID: sid, Source: db.TodoSourceChat}); err != nil {
				t.Fatal(err)
			}
		}
	}
	chat, _ := d.CreateSession("projects/app", "대화")
	mk(chat.ID, 11)
	got := sessionTodosBlock(d, chat, time.Now())
	if n := strings.Count(got, "\n- item-"); n != 10 {
		t.Errorf("item lines = %d, want 10\n%s", n, got)
	}
	if !strings.Contains(got, "그 밖에 1개") {
		t.Errorf("no overflow line:\n%s", got)
	}
	if strings.Index(got, "item-00") > strings.Index(got, "item-01") {
		t.Errorf("not oldest first:\n%s", got)
	}
	role, _ := d.CreateSession("projects/app", "📋 카드")
	if _, err := d.ExecForTest(`UPDATE sessions SET role = 'planner' WHERE id = ?`, role.ID); err != nil {
		t.Fatal(err)
	}
	mk(role.ID, 2)
	if got := sessionTodosBlock(d, role, time.Now()); got != "" {
		t.Errorf("delegation session got todos:\n%s", got)
	}
}
