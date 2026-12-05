package handlers

// D-017 (REQ-04-001): an epic is auto-merged only when every condition is confirmed passed
// (an unrecorded pre-review smoke is not); a hold is routed to an automatic handler by its
// reason first, and only an unknown reason goes straight to the human.

import (
	"testing"

	"claude-remote/models"
)

func TestFixed_D017_AnyUnconfirmedConditionHoldsAndHoldIsRoutedFirst(t *testing.T) {
	h := &ExecPipelineHandler{}
	files := []ChangedFile{{Path: "backend/a.go", Status: "M"}, {Path: "backend/a_test.go", Status: "M"}}
	approved := "머지 권고: 머지 가능"
	if allow, reasons := h.evaluateQualityGates(&models.Epic{ReviewReport: approved, Deliberation: `{"smoke_tree_sha":"abc123","smoke_pass":true}`}, files); !allow {
		t.Fatalf("all conditions passed but held: %v", reasons)
	}
	if allow, _ := h.evaluateQualityGates(&models.Epic{ReviewReport: approved}, files); allow {
		t.Error("an unrecorded pre-review smoke must not auto-merge")
	}
	for reason, want := range map[string]string{
		"pre-review smoke failed (tree abcdef12)":    gateHoldSmokeFail,
		"discipline violations: a_test.go (rule A2)": gateHoldDiscipline,
		"open findings":          gateHoldFindings,
		"business verdict: KILL": gateHoldHuman,
		"":                       gateHoldHuman,
	} {
		if got := gateHoldKind(reason); got != want {
			t.Errorf("gateHoldKind(%q) = %q, want %q", reason, got, want)
		}
	}
}
