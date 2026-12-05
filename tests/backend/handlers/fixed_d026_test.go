package handlers

// D-026 (REQ-07-007): dismissing an attention item closes only the item; the source epic
// keeps its status.

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"

	"claude-remote/db"
)

func TestFixed_D026_DismissLeavesSourceUnchanged(t *testing.T) {
	database, err := db.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	h := NewAttentionHandler(database, nil, nil, nil)
	epic, _ := database.CreateEpic("ws/p", "e", nil)
	database.UpdateEpicStatus(epic.ID, "awaiting_approval")
	h.Reconcile()
	items, _ := database.ListAttention(nil, 0)
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	rr := httptest.NewRecorder()
	h.HandleItem(rr, httptest.NewRequest(http.MethodPost, "/api/attention/"+strconv.FormatInt(items[0].ID, 10)+"/dismiss", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("dismiss: %d %s", rr.Code, rr.Body.String())
	}
	if it, _ := database.GetAttention(items[0].ID); it.State != "dismissed" {
		t.Errorf("item state %q, want dismissed", it.State)
	}
	if e, _ := database.GetEpic(epic.ID); e.Status != "awaiting_approval" {
		t.Errorf("dismiss changed the epic to %q", e.Status)
	}
}
