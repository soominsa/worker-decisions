package config_test

// D-033 (REQ-07-148): the B auto-proceed list is openexec.human_wait_auto_kinds; unset means
// every B kind, an empty list approves nothing, a listed kind is the only one approved.

import (
	"os"
	"path/filepath"
	"testing"

	"claude-remote/config"
)

func fixedD033Load(t *testing.T, yaml string) *config.Config {
	t.Helper()
	t.Setenv("AI_PROVIDER", "gemini") // no claude-binary lookup
	for _, d := range config.RuntimeSettings {
		if d.EnvVar != "" {
			t.Setenv(d.EnvVar, "") // an env override would hide the file value
		}
	}
	p := filepath.Join(t.TempDir(), "config.yaml")
	body := "workspaces:\n  - name: p\n    label: P\n    path: " + t.TempDir() + "\n" + yaml
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(p)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestFixed_D033_AutoKindsDefaultEmptyAndListed(t *testing.T) {
	all := []string{"merge_conflict_keep_both", "bug_verify_recommendation", "spec_conflict_recommendation",
		"gate_hold_inspection", "human_wait_overdue_inspection", "bug_verify_start", "session_todo_dispatch"}
	unset := fixedD033Load(t, "")
	for _, k := range all {
		if !unset.OE().HumanWaitAuto(k) {
			t.Errorf("unset list: %s not approved by default", k)
		}
	}
	empty := fixedD033Load(t, "openexec:\n  human_wait_auto_kinds: []\n")
	for _, k := range all {
		if empty.OE().HumanWaitAuto(k) {
			t.Errorf("empty list approved %s", k)
		}
	}
	one := fixedD033Load(t, "openexec:\n  human_wait_auto_kinds: [\"merge_conflict_keep_both\"]\n")
	if !one.OE().HumanWaitAuto("merge_conflict_keep_both") || one.OE().HumanWaitAuto("bug_verify_recommendation") {
		t.Error("a listed kind must be the only one approved")
	}
}
