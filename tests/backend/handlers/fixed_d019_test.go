package handlers

// D-019 (REQ-04-009): a test file added without a matching code change in the same diff
// holds auto-merge (rule A2); a test next to its changed code, or one declared in the
// plan's test_files, is in scope.

import (
	"strings"
	"testing"
)

func TestFixed_D019_OutOfScopeTestFileFlagged(t *testing.T) {
	files := []ChangedFile{
		{Path: "backend/handlers/a.go", Status: "M"},
		{Path: "backend/handlers/a_test.go", Status: "M"},
		{Path: "cli/cmd/orphan_test.go", Status: "A"},
		{Path: "backend/agents/declared_test.go", Status: "A"},
	}
	got := strings.Join(classifyDisciplineViolations(files, map[string]bool{"backend/agents/declared_test.go": true}), "\n")
	if !strings.Contains(got, "cli/cmd/orphan_test.go (rule A2)") {
		t.Errorf("orphan test not flagged: %q", got)
	}
	for _, ok := range []string{"backend/handlers/a_test.go", "declared_test.go"} {
		if strings.Contains(got, ok) {
			t.Errorf("in-scope %s flagged: %q", ok, got)
		}
	}
}
