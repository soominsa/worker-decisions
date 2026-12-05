package claude

// D-055 (REQ-07-142): open plan items of other sessions on the same plan file (same project)
// are added as a separate part; other plan files, other projects and sessions without plan
// items get none.

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"claude-remote/db"
	"claude-remote/models"
)

func TestFixed_D055_SamePlanPeersOnly(t *testing.T) {
	d, err := db.New(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	sess := func(project string) *models.Session { s, _ := d.CreateSession(project, "s"); return s }
	todo := func(s *models.Session, title, src, ref, key string) {
		if _, err := d.CreateTodo(models.Todo{ProjectName: s.ProjectName, Title: title, DueDate: "2026-11-24", SessionID: s.ID, Source: src, SourceRef: ref, SourceKey: key}); err != nil {
			t.Fatal(err)
		}
	}
	me, peer, other, krill := sess("projects/app"), sess("projects/app"), sess("projects/app"), sess("projects/krill")
	todo(me, "mine", db.TodoSourcePlan, "plans/79.md#14", "A")
	todo(peer, "peer-item", db.TodoSourcePlan, "plans/79.md#13", "B")
	todo(other, "other-plan-item", db.TodoSourcePlan, "plans/80.md#1", "C")
	todo(krill, "krill-item", db.TodoSourcePlan, "plans/79.md#13", "D")
	got := sessionTodosBlock(d, me, time.Now())
	if !strings.Contains(got, "peer-item") {
		t.Errorf("same-plan peer missing:\n%s", got)
	}
	for _, bad := range []string{"other-plan-item", "krill-item"} {
		if strings.Contains(got, bad) {
			t.Errorf("has %q:\n%s", bad, got)
		}
	}
	chatOnly := sess("projects/app")
	todo(chatOnly, "chat-only", db.TodoSourceChat, "", "")
	if got := sessionTodosBlock(d, chatOnly, time.Now()); strings.Contains(got, "peer-item") {
		t.Errorf("session without plan items got peers:\n%s", got)
	}
}
