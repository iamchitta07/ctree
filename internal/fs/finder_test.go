package fs

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func createFinderFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()

	files := []string{
		"Main.go",
		"README.md",
		"src/app.go",
		"src/config.json",
		".hidden",
		".hidden-dir/secret.go",
		"vendor/dep.go",
	}

	for _, name := range files {
		path := filepath.Join(root, name)

		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatalf("create directory for %q: %v", name, err)
		}

		if err := os.WriteFile(path, []byte("test"), 0644); err != nil {
			t.Fatalf("create file %q: %v", name, err)
		}
	}
	return root
}

func relativeResultPaths(t *testing.T, root string, results []FindResult) []string {
	t.Helper()

	paths := make([]string, 0, len(results))

	for _, result := range results {
		relative, err := filepath.Rel(root, result.Path)
		if err != nil {
			t.Fatalf("get relative path %v", err)
		}

		paths = append(paths, filepath.ToSlash(relative))
	}
	sort.Strings(paths)
	return paths
}

func TestFind(t *testing.T) {
	tests := []struct {
		name    string
		options FindOptions
		want    []string
	}{
		{
			name: "exact filename",
			options: FindOptions{
				Pattern: "Main.go",
			},
			want: []string{"Main.go"},
		},
		{
			name: "wildcard matching",
			options: FindOptions{
				Pattern: "*.go",
			},
			want: []string{
				"Main.go",
				"src/app.go",
				"vendor/dep.go",
			},
		},
		{
			name: "case insensitive matching",
			options: FindOptions{
				Pattern: "main.go",
			},
			want: []string{"Main.go"},
		},
		{
			name: "substring query",
			options: FindOptions{
				Pattern: "app",
			},
			want: []string{"src/app.go"},
		},
		{
			name: "regular expression query",
			options: FindOptions{
				Pattern: "^main\\.go$",
				Regex:   true,
			},
			want: []string{"Main.go"},
		},
		{
			name: "file type filter",
			options: FindOptions{
				Pattern: "src",
				Type:    "file",
			},
			want: []string{},
		},
		{
			name: "depth limit",
			options: FindOptions{
				Pattern:  "*.go",
				Depth:    1,
				DepthSet: true,
			},
			want: []string{"Main.go"},
		},
		{
			name: "nested directory search",
			options: FindOptions{
				Pattern: "app.go",
			},
			want: []string{"src/app.go"},
		},
		{
			name: "hidden entries excluded by default",
			options: FindOptions{
				Pattern: "*.go",
			},
			want: []string{
				"Main.go",
				"src/app.go",
				"vendor/dep.go",
			},
		},
		{
			name: "include hidden entries",
			options: FindOptions{
				Pattern:       "*.go",
				IncludeHidden: true,
			},
			want: []string{
				".hidden-dir/secret.go",
				"Main.go",
				"src/app.go",
				"vendor/dep.go",
			},
		},
		{
			name: "exclude directory and its contents",
			options: FindOptions{
				Pattern:  "*.go",
				Excludes: []string{"vendor"},
			},
			want: []string{
				"Main.go",
				"src/app.go",
			},
		},
		{
			name: "exclude matching files",
			options: FindOptions{
				Pattern:  "*",
				Excludes: []string{"*.json"},
			},
			want: []string{
				"Main.go",
				"README.md",
				"src",
				"src/app.go",
				"vendor",
				"vendor/dep.go",
			},
		},
		{
			name: "find directories",
			options: FindOptions{
				Pattern: "src",
			},
			want: []string{"src"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := createFinderFixture(t)

			tt.options.Root = root
			results, err := Find(tt.options)
			if err != nil {
				t.Fatalf("Find() error: %v", err)
			}

			got := relativeResultPaths(t, root, results)

			if len(got) != len(tt.want) {
				t.Fatalf("Find() returned %v, want %v", got, tt.want)
			}

			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Errorf("Find() result[%d]: %s, want: %s", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestFindInvalidOptions(t *testing.T) {
	root := createFinderFixture(t)

	filePath := filepath.Join(root, "README.md")

	if err := os.WriteFile(filePath, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		options FindOptions
	}{
		{
			name: "empty pattern",
			options: FindOptions{
				Root: root,
			},
		},
		{
			name: "invalid pattern",
			options: FindOptions{
				Root:    root,
				Pattern: "[",
			},
		},
		{
			name: "nonexistent root",
			options: FindOptions{
				Root:    filepath.Join(root, "does-not-exist"),
				Pattern: "*.go",
			},
		},
		{
			name: "root is a file",
			options: FindOptions{
				Root:    filePath,
				Pattern: "*.go",
			},
		},
		{
			name: "invalid exclusion pattern",
			options: FindOptions{
				Root:     root,
				Pattern:  "*.go",
				Excludes: []string{"["},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Find(tt.options)

			if err == nil {
				t.Fatal("Find() expected an error, got nil")
			}
		})
	}
}

func TestFindSymlink(t *testing.T) {
	root := createFinderFixture(t)

	target := filepath.Join(root, "src")
	link := filepath.Join(root, "linked-src")

	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}

	results, err := Find(FindOptions{
		Root:    root,
		Pattern: "linked-*",
	})
	if err != nil {
		t.Fatalf("Find() error = %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("Find() returned %d results, want 1", len(results))
	}

	if !results[0].IsSymlink {
		t.Error("expected result to be identified as a symlink")
	}

	if results[0].IsDir {
		t.Error("expected symlink to be reported as a non-directory entry")
	}
}

func TestFindInTree(t *testing.T) {
	tree := &Tree{
		Root: &Node{
			Name:  "ctree",
			Path:  "/project/ctree",
			IsDir: true,
			Children: []*Node{
				{
					Name:  "internal",
					Path:  "/project/ctree/internal",
					IsDir: true,
					Children: []*Node{
						{
							Name: "finder.go",
							Path: "/project/ctree/internal/finder.go",
						},
						{
							Name: "finder_test.go",
							Path: "/project/ctree/internal/finder_test.go",
						},
						{
							Name: "tree.go",
							Path: "/project/ctree/internal/tree.go",
						},
					},
				},
			},
		},
	}

	results, err := FindInTree(tree, "find*")
	if err != nil {
		t.Fatalf("FindInTree() error = %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	if results[0].Name != "finder.go" {
		t.Errorf("expected finder.go, got %s", results[0].Name)
	}

	if results[1].Name != "finder_test.go" {
		t.Errorf("expected finder_test.go, got %s", results[1].Name)
	}
}
