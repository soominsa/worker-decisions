package handlers_test

// D-069 (REQ-07-138): there is no hand-set work state — PUT /api/sessions/{id}/work-state is not served
// and the session keeps no stored state.

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
)

func TestFixed_D069_NoHandSetWorkState(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	h := handlers.NewSessionsHandler(d, t.TempDir(), nil, nil, config.ClaudeConfig{})
	s, _ := d.CreateSession("ws/p", "chat")
	for _, body := range []string{`{"state":"active"}`, `{"state":"later"}`, `{"state":""}`} {
		rec := httptest.NewRecorder()
		if h.ServeAction(rec, httptest.NewRequest(http.MethodPut, "/api/sessions/"+s.ID+"/work-state", strings.NewReader(body))) {
			t.Fatalf("work-state %s was served: %d %s", body, rec.Code, rec.Body.String())
		}
	}
	if got, err := d.GetSession(s.ID); err != nil || got.WorkState != "" {
		t.Fatalf("state = %q (%v), want none", got.WorkState, err)
	}
}
