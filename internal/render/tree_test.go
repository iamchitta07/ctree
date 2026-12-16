package render

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/iamchitta07/ctree/internal/fs"
)

func TestRender(t *testing.T) {
	tree := &fs.Tree{
		Root: &fs.Node{
			Name:  "root",
			IsDir: true,
			Children: []*fs.Node{
				{
					Name:  "alpha",
					IsDir: true,
					Children: []*fs.Node{
						{Name: "first.go"},
						{Name: "second.go"},
					},
				},
				{
					Name:  "beta",
					IsDir: true,
					Children: []*fs.Node{
						{Name: "main.go"},
					},
				},
			},
		},
	}

	got := Render(tree)

	want := "root/\n" +
		"├── alpha/\n" +
		"│   ├── first.go\n" +
		"│   └── second.go\n" +
		"└── beta/\n" +
		"    └── main.go\n"

	if got != want {
		t.Errorf("Render() mismatch\nGot:\n%s\nWant:\n%s", got, want)
	}
}

func TestRenderNilTree(t *testing.T) {
	if got := Render(nil); got != "" {
		t.Errorf("Render(nil) = %q, want empty string", got)
	}
}

func TestBuildHighlightSet(t *testing.T) {
	rootPath := filepath.Join("project", "ctree")

	tree := &fs.Tree{
		Root: &fs.Node{
			Name:  "ctree",
			Path:  rootPath,
			IsDir: true,
			Children: []*fs.Node{
				{
					Name:  "internal",
					Path:  filepath.Join(rootPath, "internal"),
					IsDir: true,
					Children: []*fs.Node{
						{
							Name:  "fs",
							Path:  filepath.Join(rootPath, "internal", "fs"),
							IsDir: true,
							Children: []*fs.Node{
								{
									Name: "finder.go",
									Path: filepath.Join(rootPath, "internal", "fs", "finder.go"),
								},
							},
						},
						{
							Name:  "render",
							Path:  filepath.Join(rootPath, "internal", "render"),
							IsDir: true,
						},
					},
				},
			},
		},
	}

	matches := []fs.FindResult{
		{
			Name: "finder.go",
			Path: filepath.Join(rootPath, "internal", "fs", "finder.go"),
		},
	}

	got := BuildHighlightSet(tree, matches)

	expectedHighlighted := []string{
		rootPath,
		filepath.Join(rootPath, "internal"),
		filepath.Join(rootPath, "internal", "fs"),
		filepath.Join(rootPath, "internal", "fs", "finder.go"),
	}

	for _, path := range expectedHighlighted {
		if _, exists := got[filepath.Clean(path)]; !exists {
			t.Errorf("expected %q to be highlighted", path)
		}
	}

	unexpectedHighlighted := []string{
		filepath.Join(rootPath, "internal", "render"),
	}

	for _, path := range unexpectedHighlighted {
		if _, exists := got[filepath.Clean(path)]; exists {
			t.Errorf("did not expect %q to be highlighted", path)
		}
	}
}

func TestRenderWithHighlights(t *testing.T) {
	rootPath := filepath.Join("project", "ctree")

	tree := &fs.Tree{
		Root: &fs.Node{
			Name:  "ctree",
			Path:  rootPath,
			IsDir: true,
			Children: []*fs.Node{
				{
					Name:  "internal",
					Path:  filepath.Join(rootPath, "internal"),
					IsDir: true,
					Children: []*fs.Node{
						{
							Name: "finder.go",
							Path: filepath.Join(rootPath, "internal", "finder.go"),
						},
						{
							Name: "tree.go",
							Path: filepath.Join(rootPath, "internal", "tree.go"),
						},
					},
				},
			},
		},
	}

	highlighted := map[string]struct{}{
		filepath.Clean(rootPath):                                         {},
		filepath.Clean(filepath.Join(rootPath, "internal")):              {},
		filepath.Clean(filepath.Join(rootPath, "internal", "finder.go")): {},
	}

	output := RenderWithHighlights(tree, highlighted, true)

	t.Logf("tree is nil: %v", tree == nil)
	t.Logf("root is nil: %v", tree == nil || tree.Root == nil)
	t.Logf("rendered output: %q", output)

	expected := []string{
		"ctree",
		"internal",
		"finder.go",
		"tree.go",
	}

	for _, value := range expected {
		if !strings.Contains(output, value) {
			t.Errorf("expected output to contain %q", value)
		}
	}

	if strings.Contains(output, "\x1b[") {
		t.Error("expected no ANSI color sequences when noColor is true")
	}
}
