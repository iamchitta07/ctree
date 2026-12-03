package render

import (
	"testing"

	"github.com/iamchitta07/ctree/internal/fs"
)

func TestRender(t *testing.T) {
	tree := &fs.Tree{
		Root: &fs.Node{
			Name: "root",
			IsDir: true,
			Children: []*fs.Node{
				{
					Name: "alpha",
					IsDir: true,
					Children: []*fs.Node{
						{Name: "first.go"},
						{Name: "second.go"},
					},
				},
				{
					Name: "beta",
					IsDir: true,
					Children: []*fs.Node{
						{Name: "main.go"},
					},
				},
			},
		},
	}

	got := Render(tree)

	want := "root\n" +
		"├── alpha\n" +
		"│   ├── first.go\n" +
		"│   └── second.go\n" +
		"└── beta\n" +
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
