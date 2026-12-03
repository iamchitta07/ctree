package fs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExportTree(t *testing.T) {
	dir := t.TempDir()
	outputPath := filepath.Join(dir, "tree.txt")

	content := "root\n├── main.go\n"

	err := ExportTree(outputPath, content)
	if err != nil {
		t.Fatalf("ExportTree() error = %v", err)
	}

	got, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("failed to read exported file: %v", err)
	}

	if string(got) != content {
		t.Errorf("Exported content = %q, want %q", string(got), content)
	}
}

func TestExportTreeEmptyPath(t *testing.T) {
	err := ExportTree("", "some content")

	if err == nil {
		t.Fatal("expected error for empty output path")
	}
}
