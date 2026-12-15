package handlers_test

// D-036 (REQ-07-150): a bug-verify talk's recommendation is applied by the system only with
// at least one full [VERIFY_EVIDENCE] line (path | command | result), once; the last
// [VERIFY_RESULT] wins; without evidence nothing changes.

import (
	"path/filepath"
	"strings"
	"testing"

	"claude-remote/config"
	"claude-remote/db"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/models"
	"claude-remote/workspace"
)

func TestFixed_D036_VerifyRecommendationNeedsEvidence(t *testing.T) {
	card := "\n```decisions\n" + `{"items":[{"id":"bug","question":"q","options":[{"label":"fixed"},{"label":"열어 두기"}],"recommend":1}]}` + "\n```"
	ev := "[VERIFY_EVIDENCE] backend/x_test.go | go test ./x | FAIL 재현\n"
	for _, c := range []struct {
		name, msg string
		applied   bool
	}{
		{"evidence + keep_open", ev + "[VERIFY_RESULT] action=keep_open" + card, true},
		{"last result wins", ev + "[VERIFY_RESULT] action=wontfix\n[VERIFY_RESULT] action=keep_open" + card, true},
		{"no evidence", "[VERIFY_RESULT] action=keep_open" + card, false},
		{"two-part evidence", "[VERIFY_EVIDENCE] a | b\n[VERIFY_RESULT] action=keep_open" + card, false},
		{"wontfix never auto", ev + "[VERIFY_RESULT] action=wontfix" + card, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { d.Close() })
			cfg := &config.Config{OpenExec: config.OpenExecConfig{HumanWaitAutoKinds: []string{"bug_verify_recommendation"}}}
			h := handlers.NewExecPipelineHandler(d, nil, workspace.NewResolver([]config.Workspace{{Name: "projects", Path: t.TempDir()}}), nil, "", nil, nil, cfg, nil)
			b, _ := d.CreateBug(models.Bug{Title: "버그", ProjectName: "projects/alpha", Source: "manual", Symptom: "s"})
			d.TransitionBug(b.ID, db.BugTransition{To: "unverified", FixCommit: "abc1234"})
			sess, _ := d.CreateSession("projects/alpha", "버그 확인")
			d.CreateMessage(sess.ID, "assistant", c.msg)
			if err := d.SetBugVerifySession(b.ID, sess.ID, "unverified"); err != nil {
				t.Fatal(err)
			}
			h.ApplyBugVerifyRecommendations()
			h.ApplyBugVerifyRecommendations() // a second tick must not act again
			got, _ := d.GetBug(b.ID)
			n := strings.Count(got.ResolutionNote, "자동 적용")
			if c.applied && (n != 1 || got.Status != "unverified") {
				t.Errorf("want one keep_open application: status %s note %q", got.Status, got.ResolutionNote)
			}
			if !c.applied && n != 0 {
				t.Errorf("applied without a valid recommendation: note %q", got.ResolutionNote)
			}
		})
	}
}
