package analyze

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"se-software-design-hw-3/internal/api"
)

func TestReportsSurviveRestartAndFilterByAssignment(t *testing.T) {
	dir := t.TempDir()
	store := func(r *http.Request) (*http.Response, error) {
		response := httptest.NewRecorder()
		if strings.HasSuffix(r.URL.Path, "1") {
			_, _ = response.WriteString("package main\n")
		}
		return response.Result(), nil
	}
	handler := openAnalyze(t, dir, store)
	const metadata = `{"student":"Студент","assignment_id":"дз-3","filename":"../решение.go","submitted_at":"2026-12-06T15:00:00Z"}`
	for _, digit := range []string{"1", "2"} {
		response := analyzeRequest(handler, http.MethodPut, "/reports/"+strings.Repeat(digit, 32), metadata)
		if response.Code != http.StatusOK {
			t.Fatalf("create report: %d %s", response.Code, response.Body)
		}
	}

	handler = openAnalyze(t, dir, store)
	response := analyzeRequest(handler, http.MethodGet, "/assignments/дз-3/reports", "")
	var summary api.Summary
	if err := json.Unmarshal(response.Body.Bytes(), &summary); response.Code != http.StatusOK || err != nil ||
		summary.Total != 2 || summary.Passed != 1 || summary.Failed != 1 ||
		len(summary.Reports) != 2 || summary.Reports[0].Filename != "../решение.go" {
		t.Fatalf("summary: %d %s", response.Code, response.Body)
	}

	other := analyzeRequest(handler, http.MethodGet, "/assignments/other/reports", "")
	if other.Code != http.StatusOK || !strings.Contains(other.Body.String(), `"reports":[]`) {
		t.Fatalf("empty summary: %d %s", other.Code, other.Body)
	}
}

func TestStoreTimeoutDoesNotCreateReport(t *testing.T) {
	dir := t.TempDir()
	handler := openAnalyze(t, dir, func(*http.Request) (*http.Response, error) {
		return nil, context.DeadlineExceeded
	})
	response := analyzeRequest(handler, http.MethodPut, "/reports/"+strings.Repeat("a", 32),
		`{"student":"student","assignment_id":"hw","filename":"main.go","submitted_at":"2026-12-06T15:00:00Z"}`)
	if response.Code != http.StatusGatewayTimeout || !strings.Contains(response.Body.String(), `"service":"store"`) {
		t.Fatalf("timeout: %d %s", response.Code, response.Body)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("expected no reports, got %v (%v)", entries, err)
	}
}

type storeTransport func(*http.Request) (*http.Response, error)

func (transport storeTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return transport(r)
}

func openAnalyze(t *testing.T, dir string, transport storeTransport) http.Handler {
	t.Helper()
	handler, err := New(dir, "http://store", &http.Client{Transport: transport})
	if err != nil {
		t.Fatal(err)
	}
	return handler
}

func analyzeRequest(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(method, path, strings.NewReader(body)))
	return response
}
