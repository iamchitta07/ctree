package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func createFindCommandFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()

	files := []string{
		"cmd/find.go",
		"cmd/find_test.go",
		"cmd/root.go",
		"internal/fs/finder.go",
		"internal/fs/finder_test.go",
		"internal/fs/tree.go",
		"README.md",
		".find-hidden",
	}

	for _, name := range files {
		path := filepath.Join(root, name)

		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatalf("create directory: %v", err)
		}

		if err := os.WriteFile(path, []byte("test content"), 0644); err != nil {
			t.Fatalf("create file %q: %v", name, err)
		}
	}

	return root
}

func executeFindCommand(
	t *testing.T,
	root string,
	args ...string,
) (string, string, error) {
	t.Helper()

	command := newFindCmd(&rootConfig{
		path:    root,
		noColor: true,
	})

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	command.SetOut(&stdout)
	command.SetErr(&stderr)
	command.SetArgs(args)

	err := command.Execute()

	return stdout.String(), stderr.String(), err
}

func TestFindCmdRendersFullTree(t *testing.T) {
	root := createFindCommandFixture(t)

	stdout, stderr, err := executeFindCommand(t, root, "find*")
	if err != nil {
		t.Fatalf("find command failed: %v", err)
	}

	if stderr != "" {
		t.Errorf("expected empty stderr, got %q", stderr)
	}

	expectedEntries := []string{
		"cmd",
		"find.go",
		"find_test.go",
		"internal",
		"fs",
		"finder.go",
		"finder_test.go",
		"tree.go",
		"README.md",
	}

	for _, entry := range expectedEntries {
		if !strings.Contains(stdout, entry) {
			t.Errorf("expected tree output to contain %q", entry)
		}
	}

	if strings.Contains(stdout, ".find-hidden") {
		t.Error("hidden file should not appear without --all")
	}
}

func TestFindCmdNoMatchesStillRendersTree(t *testing.T) {
	root := createFindCommandFixture(t)

	stdout, stderr, err := executeFindCommand(
		t,
		root,
		"nothing-matches-this",
	)

	if err != nil {
		t.Fatalf("find command failed: %v", err)
	}

	if !strings.Contains(stderr, "No matches found.") {
		t.Errorf("expected no-match message, got %q", stderr)
	}

	if !strings.Contains(stdout, "README.md") {
		t.Error("expected complete tree to be rendered even without matches")
	}
}

func TestFindCmdExclude(t *testing.T) {
	root := createFindCommandFixture(t)

	stdout, _, err := executeFindCommand(
		t,
		root,
		"find*",
		"--exclude",
		"*_test.go",
	)

	if err != nil {
		t.Fatalf("find command failed: %v", err)
	}

	if !strings.Contains(stdout, "find.go") {
		t.Error("expected find.go to appear")
	}

	if strings.Contains(stdout, "find_test.go") {
		t.Error("find_test.go should be excluded")
	}

	if strings.Contains(stdout, "finder_test.go") {
		t.Error("finder_test.go should be excluded")
	}
}

func TestFindCmdIncludeHidden(t *testing.T) {
	root := createFindCommandFixture(t)

	stdout, _, err := executeFindCommand(
		t,
		root,
		".find*",
		"--all",
	)

	if err != nil {
		t.Fatalf("find command failed: %v", err)
	}

	if !strings.Contains(stdout, ".find-hidden") {
		t.Error("expected hidden file to appear with --all")
	}
}

func TestFindCmdSubstringAndType(t *testing.T) {
	root := createFindCommandFixture(t)
	stdout, _, err := executeFindCommand(t, root, "find", "--type", "file")
	if err != nil {
		t.Fatalf("find command failed: %v", err)
	}
	if !strings.Contains(stdout, "[MATCH] "+filepath.Join("cmd", "find.go")) ||
		!strings.Contains(stdout, "[MATCH] "+filepath.Join("cmd", "find_test.go")) {
		t.Fatalf("expected matching file paths, got:\n%s", stdout)
	}
	if strings.Contains(stdout, "[MATCH] cmd\n") {
		t.Fatalf("directory must not be a file match, got:\n%s", stdout)
	}
}

func TestFindCmdRegex(t *testing.T) {
	root := createFindCommandFixture(t)
	stdout, _, err := executeFindCommand(t, root, "^find\\.go$", "--regex")
	if err != nil {
		t.Fatalf("find command failed: %v", err)
	}
	if !strings.Contains(stdout, "[MATCH] "+filepath.Join("cmd", "find.go")) ||
		strings.Contains(stdout, "[MATCH] "+filepath.Join("cmd", "find_test.go")) {
		t.Fatalf("expected regex to select only find.go, got:\n%s", stdout)
	}
}
