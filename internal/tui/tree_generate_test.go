package tui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/iamchitta07/ctree/internal/fs"
	"github.com/iamchitta07/ctree/internal/render"
)

func TestGenerateTree(t *testing.T) {
	tests := []struct {
		name       string
		config     treeConfig
		wantExport bool
		wantFile   string
	}{
		{
			name: "generate tree without export",
			config: treeConfig{
				depth: -1,
			},
			wantExport: false,
		},
		{
			name: "generate tree with default export filename",
			config: treeConfig{
				depth:  -1,
				export: true,
				output: "",
			},
			wantExport: true,
			wantFile:   "ctree.txt",
		},
		{
			name: "generate tree with custom export filename",
			config: treeConfig{
				depth:  -1,
				export: true,
				output: "project-tree.txt",
			},
			wantExport: true,
			wantFile:   "project-tree.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()

			err := os.Mkdir(filepath.Join(root, "cmd"), 0755)
			if err != nil {
				t.Fatal(err)
			}

			err = os.WriteFile(
				filepath.Join(root, "main.go"),
				[]byte("package main"),
				0644,
			)
			if err != nil {
				t.Fatal(err)
			}

			err = os.WriteFile(
				filepath.Join(root, "cmd", "root.go"),
				[]byte("package cmd"),
				0644,
			)
			if err != nil {
				t.Fatal(err)
			}

			// Snapshot the expected tree before an export file is written.
			expectedTree, err := fs.BuildTree(fs.TreeOptions{
				Root:          root,
				Depth:         tt.config.depth,
				Excludes:      tt.config.excludes,
				IncludeHidden: tt.config.includeHidden,
				DirsOnly:      tt.config.dirsOnly,
				ShowSize:      tt.config.showSize,
				GitIgnore:     tt.config.gitIgnore,
			})
			if err != nil {
				t.Fatal(err)
			}
			expectedOutput := render.Render(expectedTree)

			// Execute the Bubble Tea command directly.
			msg := generateTree(root, tt.config)()

			result, ok := msg.(treeGeneratedMsg)
			if !ok {
				t.Fatal("expected treeGeneratedMsg")
			}

			if result.err != nil {
				t.Fatalf("generateTree() error = %v", result.err)
			}

			if result.output == "" {
				t.Fatal("expected rendered tree output")
			}

			if result.output != expectedOutput {
				t.Error("TUI output differs from existing renderer output")
			}

			exportPath := filepath.Join(root, tt.wantFile)

			if tt.wantExport {
				if result.exportErr != nil {
					t.Fatalf("export error = %v", result.exportErr)
				}

				content, err := os.ReadFile(exportPath)
				if err != nil {
					t.Fatalf("expected export file: %v", err)
				}

				if string(content) != result.output {
					t.Error("exported content differs from rendered output")
				}
			} else {
				if result.exportPath != "" {
					t.Error("unexpected export path when export is disabled")
				}
			}
		})
	}
}

func TestGenerateTreeInvalidRoot(t *testing.T) {
	config := initialTreeConfig()

	msg := generateTree(
		filepath.Join(t.TempDir(), "does-not-exist"),
		config,
	)()

	result, ok := msg.(treeGeneratedMsg)
	if !ok {
		t.Fatal("expected treeGeneratedMsg")
	}

	if result.err == nil {
		t.Fatal("expected an error for an invalid root")
	}
}
