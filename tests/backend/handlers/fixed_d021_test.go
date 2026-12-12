package handlers

// D-021 (REQ-05-003): the project-fact seed from docs runs once per project and reads
// ARCHITECTURE.md, never CLAUDE.md.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"claude-remote/config"
	"claude-remote/db/dbtest"
)

func TestFixed_D021_SeedOncePerProjectArchitectureNotClaudeMD(t *testing.T) {
	database, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "ARCHITECTURE.md"), []byte("# Arch\nARCH-ONLY-MARKER uses sqlite"), 0o644)
	os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("CLAUDE-ONLY-MARKER"), 0o644)
	var prompts []string
	h := &ExecPipelineHandler{db: database, cfg: &config.Config{}, printFn: func(_ context.Context, _, _, prompt string) (string, error) {
		prompts = append(prompts, prompt)
		return "[]", nil
	}}
	epic, _ := database.CreateEpic("projects/test-project", "direction", nil)
	h.seedProjectFactsFromDocs(epic.ID, "projects/seed", dir)
	h.seedProjectFactsFromDocs(epic.ID, "projects/seed", dir)
	if len(prompts) != 1 {
		t.Fatalf("seed calls = %d, want 1 per project", len(prompts))
	}
	if !strings.Contains(prompts[0], "ARCH-ONLY-MARKER") || strings.Contains(prompts[0], "CLAUDE-ONLY-MARKER") {
		t.Errorf("seed prompt must hold ARCHITECTURE.md and not CLAUDE.md")
	}
}
