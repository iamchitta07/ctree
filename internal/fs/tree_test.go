package fs

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestBuildTree(t *testing.T) {
	root := t.TempDir()

	srcDir := filepath.Join(root, "src")

	if err := os.Mkdir(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}

	mainFile := filepath.Join(srcDir, "main.go")

	if err := os.WriteFile(mainFile, []byte("package main"), 0o644); err != nil {
		t.Fatal(err)
	}

	readme := filepath.Join(root, "README.md")

	if err := os.WriteFile(readme, []byte("# Project"), 0o644); err != nil {
		t.Fatal(err)
	}

	tree, err := BuildTree(TreeOptions{Root: root, Depth: -1})
	if err != nil {
		t.Fatalf("BuildTree returned an error: %v", err)
	}

	if !tree.Root.IsDir {
		t.Fatal("expected root node to be a directory")
	}

	if len(tree.Root.Children) != 2 {
		t.Fatalf(
			"expected 2 root children, got %d",
			len(tree.Root.Children),
		)
	}

	var srcNode *Node

	for _, child := range tree.Root.Children {
		if child.Name == "src" {
			srcNode = child
			break
		}
	}

	if srcNode == nil {
		t.Fatal("src directory not found")
	}

	if len(srcNode.Children) != 1 {
		t.Fatalf(
			"expected 1 child inside src, got %d",
			len(srcNode.Children),
		)
	}

	if srcNode.Children[0].Name != "main.go" {
		t.Fatalf(
			"expected main.go, got %s",
			srcNode.Children[0].Name,
		)
	}
}

func TestTreeWalk(t *testing.T) {
	tree := &Tree{
		Root: &Node{
			Name:  "project",
			IsDir: true,
			Children: []*Node{
				{
					Name:  "src",
					IsDir: true,
					Children: []*Node{
						{
							Name:  "main.go",
							IsDir: false,
						},
					},
				},
				{
					Name:  "README.md",
					IsDir: false,
				},
			},
		},
	}

	var visited []string

	err := tree.Walk(func(node *Node) error {
		visited = append(visited, node.Name)
		return nil
	})

	if err != nil {
		t.Fatalf("Walk returned an error: %v", err)
	}

	expected := []string{
		"project",
		"src",
		"main.go",
		"README.md",
	}

	if len(visited) != len(expected) {
		t.Fatalf(
			"expected %d visited nodes, got %d",
			len(expected),
			len(visited),
		)
	}

	for i, name := range expected {
		if visited[i] != name {
			t.Errorf(
				"position %d: expected %q, got %q",
				i,
				name,
				visited[i],
			)
		}
	}
}

func TestBuildTreeDepth(t *testing.T) {
	root := t.TempDir()

	paths := []string{
		"README.md",
		filepath.Join("src", "main.go"),
		filepath.Join("src", "utils", "helper.go"),
		filepath.Join("tests", "main_test.go"),
	}

	for _, path := range paths {
		fullPath := filepath.Join(root, path)

		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(fullPath, []byte("test"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name          string
		depth         int
		expectedCount int
	}{
		{"root only", 0, 1},
		{"one level", 1, 4},
		{"two levels", 2, 7},
		{"unlimited", -1, 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree, err := BuildTree(TreeOptions{
				Root:  root,
				Depth: tt.depth,
			})
			if err != nil {
				t.Fatalf("BuildTree() error = %v", err)
			}

			count := 0
			err = tree.Walk(func(node *Node) error {
				count++
				return nil
			})
			if err != nil {
				t.Fatalf("Tree.Walk() error = %v", err)
			}

			if count != tt.expectedCount {
				t.Errorf(
					"node count = %d, want %d",
					count,
					tt.expectedCount,
				)
			}
		})
	}
}

func TestBuildTreeExcludes(t *testing.T) {
	root := t.TempDir()

	paths := []string{
		"README.md",
		filepath.Join("src", "main.go"),
		filepath.Join("src", "utils", "helper.go"),
		filepath.Join("tests", "main_test.go"),
	}

	for _, path := range paths {
		fullPath := filepath.Join(root, path)

		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(fullPath, []byte("test"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name          string
		excludes      []string
		expectedCount int
	}{
		{
			name:          "exclude directory",
			excludes:      []string{"src"},
			expectedCount: 4,
		},
		{
			name:          "exclude markdown files",
			excludes:      []string{"*.md"},
			expectedCount: 7,
		},
		{
			name:          "exclude matching filenames",
			excludes:      []string{"main*"},
			expectedCount: 6,
		},
		{
			name:          "exclude nested directory",
			excludes:      []string{"utils"},
			expectedCount: 6,
		},
		{
			name:          "no exclusions",
			excludes:      nil,
			expectedCount: 8,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree, err := BuildTree(TreeOptions{
				Root:     root,
				Depth:    -1,
				Excludes: tt.excludes,
			})
			if err != nil {
				t.Fatalf("BuildTree() error = %v", err)
			}

			count := 0

			err = tree.Walk(func(node *Node) error {
				count++
				return nil
			})
			if err != nil {
				t.Fatalf("Tree.Walk() error = %v", err)
			}

			if count != tt.expectedCount {
				t.Errorf(
					"node count = %d, want %d",
					count,
					tt.expectedCount,
				)
			}
		})
	}
}

func TestBuildTreeInvalidExcludePattern(t *testing.T) {
	root := t.TempDir()

	_, err := BuildTree(TreeOptions{
		Root:     root,
		Depth:    -1,
		Excludes: []string{"["},
	})

	if err == nil {
		t.Fatal("expected an error for invalid exclude pattern")
	}
}

func TestBuildTreeHidden(t *testing.T) {
	root := t.TempDir()

	paths := []string{
		"README.md",
		".env",
		filepath.Join("src", "main.go"),
		filepath.Join(".git", "config"),
	}

	for _, path := range paths {
		fullPath := filepath.Join(root, path)

		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(fullPath, []byte("test"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name          string
		includeHidden bool
		expectedCount int
	}{
		{"hidden excluded", false, 4},
		{"hidden included", true, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree, err := BuildTree(TreeOptions{
				Root:          root,
				Depth:         -1,
				IncludeHidden: tt.includeHidden,
			})
			if err != nil {
				t.Fatalf("BuildTree() error = %v", err)
			}

			count := 0
			err = tree.Walk(func(node *Node) error {
				count++
				return nil
			})
			if err != nil {
				t.Fatalf("Tree.Walk() error = %v", err)
			}

			if count != tt.expectedCount {
				t.Errorf("node count = %d, want %d", count, tt.expectedCount)
			}
		})
	}
}

func TestBuildTreeSorting(t *testing.T) {
	root := t.TempDir()

	entries := []string{
		"zebra.txt",
		"Apple.txt",
		"banana.txt",
		"Zoo/",
		"alpha/",
		"Beta/",
	}

	for _, entry := range entries {
		fullPath := filepath.Join(root, entry)

		if strings.HasSuffix(entry, "/") {
			if err := os.MkdirAll(fullPath, 0755); err != nil {
				t.Fatal(err)
			}
		} else {
			if err := os.WriteFile(fullPath, []byte("test"), 0644); err != nil {
				t.Fatal(err)
			}
		}
	}

	tree, err := BuildTree(TreeOptions{
		Root:  root,
		Depth: -1,
	})
	if err != nil {
		t.Fatalf("BuildTree() error = %v", err)
	}

	var got []string

	for _, child := range tree.Root.Children {
		suffix := child.Name
		if child.IsDir {
			suffix += "/"
		}
		got = append(got, suffix)
	}

	want := []string{
		"alpha/",
		"Beta/",
		"Zoo/",
		"Apple.txt",
		"banana.txt",
		"zebra.txt",
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("children = %v, want %v", got, want)
	}
}

func TestBuildTreeSymlink(t *testing.T) {
	root := t.TempDir()

	// Create a directory outside the tree.
	targetDir := t.TempDir()

	targetFile := filepath.Join(targetDir, "secret.txt")

	if err := os.WriteFile(targetFile, []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}

	// Create a symlink inside our project pointing to targetDir.
	linkPath := filepath.Join(root, "external")

	if err := os.Symlink(targetDir, linkPath); err != nil {
		t.Skipf("symlink creation is not supported: %v", err)
	}

	// Build the tree.
	tree, err := BuildTree(TreeOptions{
		Root:  root,
		Depth: -1,
	})
	if err != nil {
		t.Fatalf("BuildTree() error = %v", err)
	}

	// Verify that the symlink exists but is not traversed.
	var symlinkFound bool
	var secretFound bool

	err = tree.Walk(func(node *Node) error {
		if node.Name == "external" {
			symlinkFound = true

			if !node.IsSymlink {
				t.Error("expected external to be identified as a symlink")
			}

			if len(node.Children) != 0 {
				t.Error("symlink should not have children")
			}
		}

		if node.Name == "secret.txt" {
			secretFound = true
		}

		return nil
	})

	if err != nil {
		t.Fatalf("Tree.Walk() error = %v", err)
	}

	if !symlinkFound {
		t.Error("expected symlink to appear in the tree")
	}

	if secretFound {
		t.Error("symlink target should not be traversed")
	}
}

func TestRecordWalkError(t *testing.T) {
	root := t.TempDir()

	tests := []struct {
		name       string
		setup      func() map[string]*Node
		errorPath  string
		wantError  bool
		wantNode   bool
		wantMarked bool
	}{
		{
			name: "mark existing directory",
			setup: func() map[string]*Node {
				childPath := filepath.Join(root, "restricted")

				child := &Node{
					Name:  "restricted",
					Path:  childPath,
					IsDir: true,
				}

				return map[string]*Node{
					root: {
						Name:     filepath.Base(root),
						Path:     root,
						IsDir:    true,
						Children: []*Node{child},
					},
					childPath: child,
				}
			},
			errorPath:  filepath.Join(root, "restricted"),
			wantNode:   true,
			wantMarked: true,
		},
		{
			name: "create inaccessible child node",
			setup: func() map[string]*Node {
				return map[string]*Node{
					root: {
						Name:  filepath.Base(root),
						Path:  root,
						IsDir: true,
					},
				}
			},
			errorPath: filepath.Join(root, "restricted"),
			wantNode:  true,
		},
		{
			name: "fail when root is inaccessible",
			setup: func() map[string]*Node {
				return map[string]*Node{}
			},
			errorPath: root,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes := tt.setup()

			err := recordWalkError(
				tt.errorPath,
				root,
				os.ErrPermission,
				nodes,
			)

			if tt.wantError && err == nil {
				t.Fatal("expected an error, got nil")
			}

			if !tt.wantError && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			node, exists := nodes[tt.errorPath]

			if exists != tt.wantNode {
				t.Fatalf(
					"node exists = %v, want %v",
					exists,
					tt.wantNode,
				)
			}

			if tt.wantMarked && node.Error == "" {
				t.Error("expected existing node to contain an error")
			}

			if tt.name == "create inaccessible child node" {
				parent := nodes[root]

				if len(parent.Children) != 1 {
					t.Errorf(
						"parent children = %d, want 1",
						len(parent.Children),
					)
				}
			}
		})
	}
}

func TestBuildTreeCombinedOptions(t *testing.T) {
	root := t.TempDir()

	paths := []string{
		".env",
		"README.md",
		filepath.Join("node_modules", "package.json"),
		filepath.Join("src", "main.go"),
		filepath.Join("src", "utils", "helper.go"),
		filepath.Join("src", "config.log"),
		filepath.Join("tests", "main_test.go"),
	}

	for _, path := range paths {
		fullPath := filepath.Join(root, path)

		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(fullPath, []byte("test"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	tree, err := BuildTree(TreeOptions{
		Root:          root,
		Depth:         2,
		Excludes:      []string{"node_modules", "*.log"},
		IncludeHidden: false,
	})

	if err != nil {
		t.Fatalf("BuildTree() error = %v", err)
	}

	var got []string

	err = tree.Walk(func(node *Node) error {
		if node.Path == root {
			return nil
		}

		relative, err := filepath.Rel(root, node.Path)
		if err != nil {
			return err
		}

		got = append(got, relative)
		return nil
	})

	if err != nil {
		t.Fatalf("Tree.Walk() error = %v", err)
	}

	want := []string{
		"src",
		filepath.Join("src", "utils"),
		filepath.Join("src", "main.go"),
		"tests",
		filepath.Join("tests", "main_test.go"),
		"README.md",
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("tree entries = %v, want %v", got, want)
	}
}

func TestBuildTreeGitIgnore(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		".gitignore": "*.tmp\n/cache/\n!keep.tmp\n",
		"drop.tmp":   "ignored",
		"keep.tmp":   "visible",
		"cache/data": "ignored directory",
		"src/app.go": "visible",
	}
	for name, content := range files {
		fullPath := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	tree, err := BuildTree(TreeOptions{Root: root, Depth: -1, GitIgnore: true})
	if err != nil {
		t.Fatalf("BuildTree() error = %v", err)
	}
	var names []string
	if err := tree.Walk(func(node *Node) error {
		names = append(names, node.Name)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(names, "\n")
	for _, hidden := range []string{"drop.tmp", "data"} {
		if strings.Contains(joined, hidden) {
			t.Errorf("gitignored entry %q appeared in tree: %s", hidden, joined)
		}
	}
	for _, visible := range []string{"keep.tmp", "app.go"} {
		if !strings.Contains(joined, visible) {
			t.Errorf("expected entry %q in tree: %s", visible, joined)
		}
	}
}

func TestBuildTreeInvalidGitIgnorePattern(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("["), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := BuildTree(TreeOptions{Root: root, Depth: -1, GitIgnore: true}); err == nil {
		t.Fatal("expected invalid .gitignore pattern to fail")
	}
}

func TestTreeWalkCallbackError(t *testing.T) {
	expectedErr := errors.New("callback failed")

	tree := &Tree{
		Root: &Node{
			Name: "project",
			Children: []*Node{
				{Name: "README.md"},
			},
		},
	}

	err := tree.Walk(func(node *Node) error {
		if node.Name == "README.md" {
			return expectedErr
		}

		return nil
	})

	if !errors.Is(err, expectedErr) {
		t.Fatalf("Walk() error = %v, want %v", err, expectedErr)
	}
}

func TestBuildTreeStructure(t *testing.T) {
	root := t.TempDir()

	nestedFile := filepath.Join("src", "main.go")
	fullPath := filepath.Join(root, nestedFile)

	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(fullPath, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	tree, err := BuildTree(TreeOptions{
		Root:  root,
		Depth: -1,
	})

	if err != nil {
		t.Fatal(err)
	}

	var verify func(*Node)

	verify = func(parent *Node) {
		for _, child := range parent.Children {
			if filepath.Dir(child.Path) != parent.Path {
				t.Errorf(
					"child %q has incorrect parent %q",
					child.Path,
					parent.Path,
				)
			}

			verify(child)
		}
	}

	verify(tree.Root)
}
