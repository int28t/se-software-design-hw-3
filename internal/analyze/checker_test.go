package analyze

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestCheckGoSourceAndArchive(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		pass bool
	}{
		{"решение.go", []byte("package main\nfunc main() {}\n"), true},
		{"bad.go", []byte("package main\nfunc"), false},
		{"empty.go", nil, false},
		{"readme.txt", []byte("source"), false},
		{"root.zip", archive(t, "go.mod", "cmd/demo/main.go"), true},
		{"wrapped.zip", archive(t, "project/go.mod", "project/cmd/demo/main.go"), true},
		{"readme.zip", archive(t, "README.md"), false},
		{"tests.zip", archive(t, "go.mod", "main_test.go"), false},
		{"unrelated.zip", archive(t, "a/go.mod", "b/main.go"), false},
		{"broken.zip", []byte("not an archive"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			passed, details := check(tt.name, tt.data)
			if passed != tt.pass || details == "" {
				t.Fatalf("check = %t, %q, want %t with details", passed, details, tt.pass)
			}
		})
	}
}

func archive(t *testing.T, names ...string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, name := range names {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte("nonempty")); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}
