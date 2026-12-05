package handlers

// D-020 (REQ-04-013): only a final review whose verdict is exactly "머지 가능" auto-merges.

import (
	"testing"

	"claude-remote/models"
)

func TestFixed_D020_FinalReviewMustApprove(t *testing.T) {
	h := &ExecPipelineHandler{}
	files := []ChangedFile{{Path: "backend/a.go", Status: "M"}}
	smoke := `{"smoke_tree_sha":"abc123","smoke_pass":true}`
	for _, c := range []struct {
		report string
		want   bool
	}{
		{"머지 권고: 머지 가능", true},
		{"머지 권고: 조건부 머지 가능", false},
		{"리뷰는 했지만 권고 줄이 없음", false},
		{"", false},
	} {
		if allow, reasons := h.evaluateQualityGates(&models.Epic{ReviewReport: c.report, Deliberation: smoke}, files); allow != c.want {
			t.Errorf("report %q: allow=%v (%v), want %v", c.report, allow, reasons, c.want)
		}
	}
}
