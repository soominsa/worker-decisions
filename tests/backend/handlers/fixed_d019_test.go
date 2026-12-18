package handlers_test

// D-019 (REQ-04-009): a test file added without a matching code change in the same diff holds
// auto-merge (rule A2); a test declared in the plan's test_files is in scope.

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

// fixedD019Gate sets up a repo whose epic branch adds files (path → content) over main and an
// epic on that branch with the given final review, deliberation (pre-review smoke record) and
// plan, and returns the auto-merge gate verdict (true = auto-merges without a human).
func fixedD019Gate(t *testing.T, files map[string]string, review, delib, plan string) bool {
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

func TestFixed_D019_OutOfScopeTestFileHolds(t *testing.T) {
	approve := "머지 권고: 머지 가능"
	green := `{"smoke_tree_sha":"abc123","smoke_pass":true}`
	files := map[string]string{"backend/a.go": "package backend\n\nfunc A() {}\n", "backend/a_test.go": "package backend\n", "cli/orphan_test.go": "package cli\n"}
	if fixedD019Gate(t, files, approve, green, "") {
		t.Error("out-of-scope test file auto-merges, want held for the human")
	}
	plan := `{"jobs":[{"id":"T1","test_files":["cli/orphan_test.go"]}]}`
	if !fixedD019Gate(t, files, approve, green, plan) {
		t.Error("test file declared in the plan holds the gate, want auto-merge")
	}
}
