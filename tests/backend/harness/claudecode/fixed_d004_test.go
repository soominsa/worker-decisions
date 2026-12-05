package claudecode_test

// D-004 (REQ-01-039): `git -C <main checkout>` from another directory cannot switch the
// main checkout's branch; the same command inside a linked worktree is allowed.

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func fixedD004Git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// fixedD004Guard feeds the chat hook a PreToolUse Bash payload; exit 2 = blocked.
func fixedD004Guard(t *testing.T, cwd, command string) int {
	t.Helper()
	payload, _ := json.Marshal(map[string]any{"tool_name": "Bash", "cwd": cwd, "tool_input": map[string]string{"command": command}})
	cmd := exec.Command("python3", filepath.Join("hooks", "guard_main_checkout.py"))
	cmd.Stdin = strings.NewReader(string(payload))
	err := cmd.Run()
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode()
	} else if err != nil {
		t.Fatalf("run guard: %v", err)
	}
	return 0
}

func TestFixed_D004_GitDashCBranchSwitchOnMainBlocked(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not available")
	}
	main := t.TempDir()
	fixedD004Git(t, main, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(main, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	fixedD004Git(t, main, "add", ".")
	fixedD004Git(t, main, "commit", "-qm", "init")
	wt := filepath.Join(t.TempDir(), "wt")
	fixedD004Git(t, main, "worktree", "add", "-q", "-b", "feat", wt)
	plain := t.TempDir()

	if code := fixedD004Guard(t, plain, "git -C "+main+" checkout -b y"); code != 2 {
		t.Errorf("git -C <main> checkout -b: exit %d, want 2 (blocked)", code)
	}
	if code := fixedD004Guard(t, plain, "git -C "+wt+" checkout -b z"); code == 2 {
		t.Errorf("git -C <linked worktree> checkout -b was blocked")
	}
}
