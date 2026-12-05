package handlers

// D-059 (REQ-07-173): the compare page shows a changed table row as a card with only the
// changed cell (column name, deleted and inserted words), and never runs document scripts.

import (
	"strings"
	"testing"
)

func TestFixed_D059_CompareCardsAndNoScript(t *testing.T) {
	before := "# 일정\n\n| 항목 | 담당 | 기한 |\n|---|---|---|\n| 배포 준비 | 형목 | 12월 10일 |\n"
	after := "# 일정\n\n| 항목 | 담당 | 기한 |\n|---|---|---|\n| 배포 준비 | 형목 | 12월 17일 |\n\n<script>alert(2)</script>\n"
	page, err := buildCompareHTML(before, after, "비교", "이전", "이후")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(page, `<span class="k">기한</span>`) || !strings.Contains(page, "<del>10일</del>") || !strings.Contains(page, "<ins>17일</ins>") {
		t.Errorf("changed cell card missing")
	}
	if strings.Contains(page, `<span class="k">담당</span>`) {
		t.Errorf("unchanged cell shown in the card")
	}
	// not run: a script-src 'none' CSP is the first head element, before any document text
	head, _, _ := strings.Cut(page, "</head>")
	if csp := strings.Index(head, `<meta http-equiv="Content-Security-Policy" content="script-src 'none'`); csp < 0 || csp != strings.Index(head, "<meta") {
		t.Errorf("no leading script-src 'none' CSP: %s", head)
	}
}
