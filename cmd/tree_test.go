package cmd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestTreeCommand(t *testing.T) {
	tempDir := t.TempDir()

	missingDir := filepath.Join(tempDir, "missing")

	tests := []struct {
		name            string
		args            []string
		wantOutput      string
		wantErr         bool
		wantErrContains string
	}{
		{
			name: "valid target directory",
			args: []string{
				"tree",
				"--path",
				tempDir,
			},
			wantOutput: "Tree command selected",
		},
		{
			name: "invalid target directory",
			args: []string{
				"tree",
				"--path",
				missingDir,
			},
			wantErr:         true,
			wantErrContains: "access target directory",
		},
		{
			name: "unexpected positional argument",
			args: []string{
				"tree",
				"unexpected",
			},
			wantErr:         true,
			wantErrContains: "unknown command",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rootCmd := newRootCmd()

			var stdout, stderr bytes.Buffer
			rootCmd.SetArgs(tt.args)
			rootCmd.SetOut(&stdout)
			rootCmd.SetErr(&stderr)

			err := rootCmd.Execute()

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				if tt.wantErrContains != "" &&
					!strings.Contains(err.Error(), tt.wantErrContains) {
					t.Fatalf(
						"expected error containing %q, got %q",
						tt.wantErrContains,
						err.Error(),
					)
				}

				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !strings.Contains(stdout.String(), tt.wantOutput) {
				t.Fatalf(
					"expected output containing %q, got %q",
					tt.wantOutput,
					stdout.String(),
				)
			}
		})
	}
}
