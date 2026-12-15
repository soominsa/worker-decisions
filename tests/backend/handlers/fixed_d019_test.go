package handlers_test

// D-019 (REQ-04-009): a test file added without a matching code change in the same diff holds
// auto-merge (rule A2); a test declared in the plan's test_files is in scope.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/workspace"
)

// fixedD019Gate sets up a repo whose epic branch adds files (path → content) over main, an
// awaiting_merge epic held for a human on that branch, and returns the gate hold reason the
// epic detail API shows (verification.gate_hold).
func fixedD019Gate(t *testing.T, files map[string]string, review, delib, plan string) string {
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
	d.SetEpicMergeNeedsHuman(epic.ID, true)
	rec := httptest.NewRecorder()
	h.HandleItem(rec, httptest.NewRequest(http.MethodGet, "/api/epics/"+epic.ID, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET epic = %d %s", rec.Code, rec.Body)
	}
	var out struct {
		Verification struct {
			GateHold string `json:"gate_hold"`
		} `json:"verification"`
	}
	json.Unmarshal(rec.Body.Bytes(), &out)
	return out.Verification.GateHold
}

func TestFixed_D019_OutOfScopeTestFileHolds(t *testing.T) {
	approve := "머지 권고: 머지 가능"
	green := `{"smoke_tree_sha":"abc123","smoke_pass":true}`
	files := map[string]string{"backend/a.go": "package backend\n\nfunc A() {}\n", "backend/a_test.go": "package backend\n", "cli/orphan_test.go": "package cli\n"}
	if hold := fixedD019Gate(t, files, approve, green, ""); !strings.Contains(hold, "cli/orphan_test.go (rule A2)") {
		t.Errorf("orphan test: hold %q, want a rule A2 hold naming it", hold)
	}
	plan := `{"jobs":[{"id":"T1","test_files":["cli/orphan_test.go"]}]}`
	if hold := fixedD019Gate(t, files, approve, green, plan); strings.Contains(hold, "rule A2") {
		t.Errorf("declared test: hold %q, want no A2 hold", hold)
	}
}
