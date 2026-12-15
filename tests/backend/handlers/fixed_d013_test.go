package handlers

// D-013 (REQ-03-013): dev_lead's spawn dispatches a new card in the same epic; a duplicate
// title of an unfinished card is not created twice; a blank spec is not dispatched.

import (
	"path/filepath"
	"strings"
	"testing"

	"claude-remote/config"
	"claude-remote/db/dbtest"
)

func TestFixed_D013_SpawnCreatesCardOnce(t *testing.T) {
	database, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	epic, _ := database.CreateEpic("projects/alpha", "dir", nil)
	if err := database.TransitionEpic(epic.ID, "", "running", "test"); err != nil {
		t.Fatal(err)
	}
	h := &ExecPipelineHandler{db: database, cfg: &config.Config{}}
	count := func() int {
		cards, _ := database.GetKanbanCardsByEpic(epic.ID)
		n := 0
		for _, c := range cards {
			if c.Title == "선행 API" {
				n++
				if !strings.HasPrefix(c.Spec, "핸들러") || c.Role != "backend" {
					t.Errorf("card carries spec=%q role=%q", c.Spec, c.Role)
				}
			}
		}
		return n
	}
	sc := &deciderSpawnCard{Title: "선행 API", Role: "backend", Spec: "핸들러"}
	if !h.spawnEpicCard(epic.ID, sc) || count() != 1 {
		t.Fatalf("spawn did not create the card (count %d)", count())
	}
	if !h.spawnEpicCard(epic.ID, sc) || count() != 1 {
		t.Fatalf("duplicate spawn: count %d, want 1 (treated as dispatched)", count())
	}
	if h.spawnEpicCard(epic.ID, &deciderSpawnCard{Title: "빈 명세", Spec: "  "}) {
		t.Error("a spawn with a blank spec was dispatched")
	}
}
