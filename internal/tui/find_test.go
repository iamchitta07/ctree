package tui

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSearchFiles(t *testing.T) {
	root := t.TempDir()

	if err := os.WriteFile(
		filepath.Join(root, "main.go"),
		[]byte("package main"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		filepath.Join(root, "README.md"),
		[]byte("# ctree"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	cmd := searchFiles(root, "*.go")
	msg := cmd()

	result, ok := msg.(findCompletedMsg)
	if !ok {
		t.Fatalf("expected findCompletedMsg, got %T", msg)
	}

	if result.err != nil {
		t.Fatalf("unexpected search error: %v", result.err)
	}

	if len(result.results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(result.results))
	}

	if result.results[0].Name != "main.go" {
		t.Errorf("expected main.go, got %s", result.results[0].Name)
	}
}
