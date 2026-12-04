package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func createFindTestFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()

	files := []string{
		"main.go",
		"README.md",
		"src/app.go",
		"vendor/dep.go",
		".hidden.go",
	}

	for _, name := range files {
		path := filepath.Join(root, name)

		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatalf("create directory: %v", err)
		}

		if err := os.WriteFile(path, []byte("test"), 0644); err != nil {
			t.Fatalf("create file: %v", err)
		}
	}

	return root
}

func TestFindCommand(t *testing.T) {
	root := createFindTestFixture(t)

	tests := []struct {
		name       string
		args       []string
		wantOutput []string
		wantError  string
	}{
		{
			name: "valid pattern",
			args: []string{"find", "main.go"},
			wantOutput: []string{
				"[FILE]",
				"main.go",
			},
		},
		{
			name: "wildcard pattern",
			args: []string{"find", "*.go"},
			wantOutput: []string{
				"main.go",
				"src",
			},
		},
		{
			name: "no matches",
			args: []string{"find", "*.xyz"},
			wantOutput: []string{
				"No matches found.",
			},
		},
		{
			name:      "missing pattern",
			args:      []string{"find"},
			wantError: "accepts 1 arg(s)",
		},
		{
			name: "include hidden entries",
			args: []string{"find", "*.go", "--all"},
			wantOutput: []string{
				".hidden.go",
			},
		},
		{
			name: "exclude vendor",
			args: []string{"find", "*.go", "--exclude", "vendor"},
			wantOutput: []string{
				"main.go",
			},
		},
		{
			name: "custom search path",
			args: []string{"find", "app.go", "--path", root},
			wantOutput: []string{
				"src",
				"app.go",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := newRootCmd()

			output := new(strings.Builder)
			cmd.SetOut(output)
			cmd.SetErr(new(strings.Builder))
			cmd.SetArgs(append(tt.args, "--path", root))

			err := cmd.Execute()

			if tt.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantError) {
					t.Fatalf("expected error containing %q, got %v", tt.wantError, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected command error: %v", err)
			}

			for _, expected := range tt.wantOutput {
				if !strings.Contains(output.String(), expected) {
					t.Errorf("expected output containing %q, got %q",
						expected, output.String())
				}
			}
		})
	}
}
