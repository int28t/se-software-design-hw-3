package gateway

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReportViewEscapesUserContent(t *testing.T) {
	handler := completeGateway(t)
	const student = "<script>alert(1)</script>"
	const source = "package main\nfunc main() {}\n"

	created := serve(handler, uploadRequest(t, student, "hw", "main.go", source))
	if created.Code != http.StatusCreated {
		t.Fatalf("submit: %d %s", created.Code, created.Body)
	}
	view := serve(handler, httptest.NewRequest(http.MethodGet, "/assignments/hw/reports/view", nil))
	html := view.Body.String()
	if view.Code != http.StatusOK || !strings.HasPrefix(view.Header().Get("Content-Type"), "text/html") ||
		strings.Contains(html, student) || !strings.Contains(html, "&lt;script&gt;") ||
		!strings.Contains(html, "main.go") || !strings.Contains(html, "Пройдена") {
		t.Fatalf("report view: %d %s", view.Code, html)
	}

	empty := serve(handler, httptest.NewRequest(http.MethodGet, "/assignments/empty/reports/view", nil))
	if empty.Code != http.StatusOK || !strings.Contains(empty.Body.String(), "По этому заданию пока нет отчётов.") {
		t.Fatalf("empty report view: %d %s", empty.Code, empty.Body)
	}
}
