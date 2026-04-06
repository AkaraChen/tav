package tempfile

import (
	"os"
	"path/filepath"
	"testing"
)

type Dir struct {
	Root string
}

func New(t testing.TB) *Dir {
	t.Helper()

	return &Dir{Root: t.TempDir()}
}

func (d *Dir) Path(path string) string {
	if path == "" {
		return d.Root
	}

	return filepath.Join(d.Root, path)
}

func (d *Dir) MkdirAll(t testing.TB, path string) string {
	t.Helper()

	fullPath := d.Path(path)
	if err := os.MkdirAll(fullPath, 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) error = %v", fullPath, err)
	}

	return fullPath
}

func (d *Dir) Write(t testing.TB, path, content string) string {
	t.Helper()

	fullPath := d.Path(path)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) error = %v", filepath.Dir(fullPath), err)
	}

	if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", fullPath, err)
	}

	return fullPath
}

func (d *Dir) Read(t testing.TB, path string) string {
	t.Helper()

	fullPath := d.Path(path)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", fullPath, err)
	}

	return string(data)
}
