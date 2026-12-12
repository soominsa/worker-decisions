package handlers_test

// D-008 (REQ-02-040): creating an epic stores the direction's invariants as their own field.

import (
	"path/filepath"
	"strings"
	"testing"

	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/workspace"
)

func TestFixed_D008_EnqueueEpicStoresInvariants(t *testing.T) {
	dir := t.TempDir()
	d, err := dbtest.Open(t, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	h := handlers.NewExecPipelineHandler(d, nil, workspace.NewResolver([]config.Workspace{{Name: "projects", Path: dir}}), nil, "", nil, nil, &config.Config{}, nil)
	for _, c := range []struct{ direction, want string }{
		{"로그 정리\n\n## 불변 제약\n- 회귀 0: 기존 기능 영향 없음\n- additive only\n", "regression-0,additive"},
		{"clean logs\n\nInvariants:\n- additive only\n", "additive"},
		{"로그 정리", ""},
	} {
		epic, err := h.EnqueueEpic("projects/p", c.direction)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := d.GetEpic(epic.ID)
		if strings.Join(got.Invariants, ",") != c.want {
			t.Errorf("direction %q: stored invariants %v, want %q", c.direction, got.Invariants, c.want)
		}
	}
}
