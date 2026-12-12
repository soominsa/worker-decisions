package handlers_test

// D-059 (REQ-07-173): a compare share page shows a changed table row as a card with only the
// changed cell (column name, deleted and inserted words), and never runs document scripts.

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"claude-remote/db/dbtest"
	"claude-remote/handlers"
)

func TestFixed_D059_CompareCardsAndNoScript(t *testing.T) {
	d, err := dbtest.Open(t, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	shares := handlers.NewDocSharesHandler(d, func(string) (string, error) { return "", errors.New("no project") })
	public := handlers.NewDocSharePublicHandler(d)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/shares", shares.HandleCollection)
	mux.HandleFunc("GET /s/{key}", public.Serve)

	before := "# 일정\n\n| 항목 | 담당 | 기한 |\n|---|---|---|\n| 배포 준비 | 형목 | 12월 10일 |\n"
	after := "# 일정\n\n| 항목 | 담당 | 기한 |\n|---|---|---|\n| 배포 준비 | 형목 | 12월 17일 |\n\n<script>alert(2)</script>\n"
	var buf bytes.Buffer
	json.NewEncoder(&buf).Encode(map[string]any{"filename": "after.md", "content": after, "compare_filename": "before.md", "compare_content": before})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/shares", &buf))
	var out map[string]any
	json.Unmarshal(rec.Body.Bytes(), &out)
	key, _ := out["key"].(string)
	if rec.Code != http.StatusCreated || key == "" {
		t.Fatalf("create = %d %s", rec.Code, rec.Body)
	}
	page := httptest.NewRecorder()
	mux.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/s/"+key, nil))
	body := page.Body.String()
	changes, _, _ := strings.Cut(body, `<section id="doc">`)
	if page.Code != http.StatusOK || !strings.Contains(changes, `<span class="k">기한</span>`) || !strings.Contains(changes, "<del>10일</del>") || !strings.Contains(changes, "<ins>17일</ins>") {
		t.Errorf("changed cell card missing (%d)", page.Code)
	}
	if strings.Contains(changes, `<span class="k">담당</span>`) {
		t.Errorf("unchanged cell shown in the card")
	}
	// not run: the page is served with a script-src 'none' policy
	csp := page.Header().Get("Content-Security-Policy")
	head, _, _ := strings.Cut(body, "</head>")
	if !strings.Contains(csp, "script-src 'none'") && !strings.Contains(head, `content="script-src 'none'`) {
		t.Errorf("no script-src 'none' policy (header %q)", csp)
	}
}
