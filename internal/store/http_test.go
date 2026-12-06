package store

import (
	"bytes"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestArtifactSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	handler := openStore(t, dir)
	const contents = "package main\n"

	created := httptest.NewRecorder()
	handler.ServeHTTP(created, httptest.NewRequest(http.MethodPost, "/artifacts", strings.NewReader(contents)))
	var artifact struct {
		ID   string `json:"artifact_id"`
		Size int    `json:"size_bytes"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &artifact); created.Code != http.StatusCreated || err != nil ||
		len(artifact.ID) != 32 || artifact.Size != len(contents) {
		t.Fatalf("create artifact: %d %s", created.Code, created.Body)
	}

	handler = openStore(t, dir)
	download := httptest.NewRecorder()
	handler.ServeHTTP(download, httptest.NewRequest(http.MethodGet, "/artifacts/"+artifact.ID, nil))
	if download.Code != http.StatusOK || download.Body.String() != contents {
		t.Fatalf("download artifact: %d %q", download.Code, download.Body)
	}

	missing := httptest.NewRecorder()
	handler.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/artifacts/"+strings.Repeat("0", 32), nil))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing artifact: %d", missing.Code)
	}
}

func TestStoreUploadLimit(t *testing.T) {
	dir := t.TempDir()
	handler := openStore(t, dir)
	const limit = 10 * 1024 * 1024
	tests := []struct{ size, status int }{
		{0, http.StatusCreated},
		{limit, http.StatusCreated},
		{limit + 1, http.StatusRequestEntityTooLarge},
	}
	for _, tt := range tests {
		request := httptest.NewRequest(http.MethodPost, "/artifacts", bytes.NewReader(make([]byte, tt.size)))
		request.ContentLength = -1
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != tt.status {
			t.Fatalf("upload %d bytes: got %d, want %d", tt.size, response.Code, tt.status)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 2 {
		t.Fatalf("expected only the two successful uploads, got %v (%v)", entries, err)
	}
}

func openStore(t *testing.T, dir string) http.Handler {
	t.Helper()
	handler, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	return handler
}
