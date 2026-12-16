package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/iamchitta07/ctree/internal/fs"
)

func TestRenderFindResults(t *testing.T) {
	tests := []struct {
		name     string
		results  []fs.FindResult
		expected []string
	}{
		{
			name: "files and directories",
			results: []fs.FindResult{
				{Name: "main.go", Path: "main.go"},
				{Name: "internal", Path: "internal", IsDir: true},
			},
			expected: []string{
				"[FILE]",
				"[DIR]",
				"main.go",
				"internal",
			},
		},
		{
			name: "symlink",
			results: []fs.FindResult{
				{Name: "link", Path: "link", IsSymlink: true},
			},
			expected: []string{"[LINK]", "link"},
		},
		{
			name:     "empty results",
			results:  nil,
			expected: []string{"No matching entries found."},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := renderFindResults(tt.results)

			for _, expected := range tt.expected {
				if !strings.Contains(output, expected) {
					t.Errorf("expected output to contain %q, got:\n%s",
						expected, output)
				}
			}
		})
	}
}

func TestRenderFindResultsShowsPathsRelativeToRoot(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "workspace", "project")
	resultPath := filepath.Join(root, "internal", "fs", "tree.go")
	output := renderFindResultsAtRoot([]fs.FindResult{{Name: "tree.go", Path: resultPath}}, 0, root)
	if !strings.Contains(output, filepath.Join("internal", "fs", "tree.go")) {
		t.Fatalf("expected relative path in result list, got:\n%s", output)
	}
	if strings.Contains(output, root) {
		t.Fatalf("result list exposed absolute root %q:\n%s", root, output)
	}
}

func TestFindActionsOfferRenameForRegularEntries(t *testing.T) {
	fileActions := findActions(fs.FindResult{Path: "note.txt"})
	if !containsAction(fileActions, "Rename Entry") || !containsAction(fileActions, "Edit File") || !containsAction(fileActions, "View File") {
		t.Fatalf("file actions = %v, want rename, edit, and view", fileActions)
	}
	dirActions := findActions(fs.FindResult{Path: "docs", IsDir: true})
	if !containsAction(dirActions, "Rename Entry") || containsAction(dirActions, "Edit File") || containsAction(dirActions, "View File") {
		t.Fatalf("directory actions = %v, want rename without file actions", dirActions)
	}
	linkActions := findActions(fs.FindResult{Path: "link", IsSymlink: true})
	if containsAction(linkActions, "Rename Entry") || containsAction(linkActions, "Edit File") {
		t.Fatalf("symlink actions = %v, should not offer content or rename operations", linkActions)
	}
}

func containsAction(actions []string, want string) bool {
	for _, action := range actions {
		if action == want {
			return true
		}
	}
	return false
}
