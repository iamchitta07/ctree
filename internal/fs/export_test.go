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

func TestExportTreeWithinRootOverwritesAtomically(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "tree.txt")
	if err := os.WriteFile(path, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ExportTreeWithinRoot(root, "tree.txt", "new"); err != nil {
		t.Fatalf("ExportTreeWithinRoot() error = %v", err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "new" {
		t.Fatalf("export content = %q, want new", content)
	}
}

func TestExportTreeWithinRootRejectsEscapeAndSymlink(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	outsideFile := filepath.Join(outside, "tree.txt")
	if err := os.WriteFile(outsideFile, []byte("safe"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ExportTreeWithinRoot(root, filepath.Join("..", "tree.txt"), "unsafe"); err == nil {
		t.Fatal("expected traversal path to be rejected")
	}
	if err := os.Symlink(outsideFile, filepath.Join(root, "link.txt")); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	if err := ExportTreeWithinRoot(root, "link.txt", "unsafe"); err == nil {
		t.Fatal("expected symlink export target to be rejected")
	}
	content, err := os.ReadFile(outsideFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "safe" {
		t.Fatalf("outside file changed to %q", content)
	}
}
