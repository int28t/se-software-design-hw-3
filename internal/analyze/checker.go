package analyze

import (
	"archive/zip"
	"bytes"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"strings"
)

func check(filename string, data []byte) (bool, string) {
	if len(data) == 0 {
		return false, "The file is empty."
	}
	switch strings.ToLower(path.Ext(filename)) {
	case ".go":
		if _, err := parser.ParseFile(token.NewFileSet(), "submission.go", data, parser.SkipObjectResolution); err != nil {
			return false, "Invalid Go syntax: " + err.Error()
		}
		return true, "Go syntax check passed."
	case ".zip":
		return checkArchive(data)
	default:
		return false, "Supported formats are .go and .zip."
	}
}

func checkArchive(data []byte) (bool, string) {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return false, "The file is not a valid ZIP archive."
	}
	modules := map[string]bool{}
	sources := map[string]bool{}
	for _, file := range archive.File {
		name := file.Name
		if !fs.ValidPath(name) || strings.ContainsRune(name, '\\') ||
			!file.Mode().IsRegular() || file.UncompressedSize64 == 0 {
			continue
		}
		if name == "go.mod" {
			modules[""] = true
		}
		folder, relative, nested := strings.Cut(name, "/")
		if nested && relative == "go.mod" {
			modules[folder] = true
		}
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			sources[""] = true
			if nested {
				sources[folder] = true
			}
		}
	}
	for folder := range modules {
		if sources[folder] {
			return true, "ZIP contains a Go module and source files."
		}
	}
	return false, "ZIP must contain a nonempty go.mod and a non-test Go source in that module."
}
