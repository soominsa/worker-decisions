package handlers_test

// D-020 (REQ-04-013): only a final review whose verdict is exactly "머지 가능" auto-merges.

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/workspace"
)

// fixedD020Gate sets up a repo whose epic branch adds files (path → content) over main and an
// epic on that branch with the given final review, deliberation (pre-review smoke record) and
// plan, and returns the auto-merge gate verdict (true = auto-merges without a human).
func fixedD020Gate(t *testing.T, files map[string]string, review, delib, plan string) bool {
	t.Helper()
	dir := t.TempDir()
	d, err := dbtest.Open(t, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	repo := filepath.Join(dir, "repo")
	git := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	os.MkdirAll(filepath.Join(repo, "backend"), 0o755)
	git("init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(repo, "backend", "a.go"), []byte("package backend\n"), 0o644)
	git("add", "-A")
	git("commit", "-qm", "init")
	git("checkout", "-qb", "epic/x")
	for p, c := range files {
		os.MkdirAll(filepath.Dir(filepath.Join(repo, p)), 0o755)
		os.WriteFile(filepath.Join(repo, p), []byte(c), 0o644)
	}
	git("add", "-A")
	git("commit", "-qm", "work")
	git("checkout", "-q", "main")

	h := handlers.NewExecPipelineHandler(d, nil, workspace.NewResolver([]config.Workspace{{Name: "projects", Path: dir}}), nil, "", nil, nil, &config.Config{}, nil)
	epic, _ := d.CreateEpic("projects/repo", "direction", nil)
	d.SetEpicBranch(epic.ID, "epic/x", "")
	d.SetEpicReviewReport(epic.ID, review)
	if delib != "" {
		d.SetEpicDeliberation(epic.ID, delib)
	}
	if plan != "" {
		d.SetEpicPlan(epic.ID, plan)
	}
	d.TransitionEpic(epic.ID, "", "awaiting_merge", "test")
	epic, err = d.GetEpic(epic.ID)
	if err != nil {
		t.Fatal(err)
	}
	allow, err := h.AutoMergeGateAllows(epic)
	if err != nil {
		t.Fatalf("gate verdict: %v", err)
	}
	return allow
}

func TestFixed_D020_FinalReviewMustApprove(t *testing.T) {
	files := map[string]string{"backend/a.go": "package backend\n\nfunc A() {}\n", "backend/a_test.go": "package backend\n"}
	green := `{"smoke_tree_sha":"abc123","smoke_pass":true}`
	if fixedD020Gate(t, files, "머지 권고: 조건부 머지 가능", green, "") {
		t.Error("conditional review verdict auto-merges, want held for the human")
	}
	if !fixedD020Gate(t, files, "머지 권고: 머지 가능", green, "") {
		t.Error("approved review holds the gate, want auto-merge")
	}
}
