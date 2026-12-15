package handlers_test

// D-026 (REQ-07-007): dismissing an attention item closes only the item; the source epic
// keeps its status.

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"

	"claude-remote/db/dbtest"
	"claude-remote/handlers"
)

func TestFixed_D026_DismissLeavesSourceUnchanged(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	h := handlers.NewAttentionHandler(d, nil, nil, nil)
	epic, _ := d.CreateEpic("ws/p", "e", nil)
	d.TransitionEpic(epic.ID, "", "awaiting_approval", "test")
	h.Reconcile()
	items, _ := d.ListAttention(nil, 0)
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	rr := httptest.NewRecorder()
	h.HandleItem(rr, httptest.NewRequest(http.MethodPost, "/api/attention/"+strconv.FormatInt(items[0].ID, 10)+"/dismiss", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("dismiss: %d %s", rr.Code, rr.Body.String())
	}
	if it, _ := d.GetAttention(items[0].ID); it.State != "dismissed" {
		t.Errorf("item state %q, want dismissed", it.State)
	}
	if e, _ := d.GetEpic(epic.ID); e.Status != "awaiting_approval" {
		t.Errorf("dismiss changed the epic to %q", e.Status)
	}
}
