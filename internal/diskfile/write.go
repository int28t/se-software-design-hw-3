package diskfile

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Write publishes a complete file in dir under name.
func Write(dir, name string, src io.Reader) (int64, error) {
	file, err := os.CreateTemp(dir, ".writing-")
	if err != nil {
		return 0, fmt.Errorf("create temporary file: %w", err)
	}
	defer func() {
		_ = file.Close()
		_ = os.Remove(file.Name())
	}()

	size, err := io.Copy(file, src)
	if err != nil {
		return 0, fmt.Errorf("write temporary file: %w", err)
	}
	if err := file.Close(); err != nil {
		return 0, fmt.Errorf("close temporary file: %w", err)
	}
	if err := os.Rename(file.Name(), filepath.Join(dir, name)); err != nil {
		return 0, fmt.Errorf("publish file: %w", err)
	}
	return size, nil
}
