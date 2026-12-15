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
			name: "Valid target directory",
			args: []string{
				"tree",
				"--path",
				tempDir,
			},
			wantOutput: "001",
		},
		{
			name: "Invalid target directory",
			args: []string{
				"tree",
				"--path",
				missingDir,
			},
			wantErr:         true,
			wantErrContains: "Access target directory",
		},
		{
			name: "Unexpected positional argument",
			args: []string{
				"tree",
				"unexpected",
				"extra",
			},
			wantErr:         true,
			wantErrContains: "Accepts at most 1 arg(s)",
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
					t.Fatal("Expected an error, got nil")
				}
				if tt.wantErrContains != "" &&
					!strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tt.wantErrContains)) {
					t.Fatalf(
						"Expected error containing %q, got %q",
						tt.wantErrContains,
						err.Error(),
					)
				}

				return
			}
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if !strings.Contains(stdout.String(), tt.wantOutput) {
				t.Fatalf(
					"Expected output containing %q, got %q",
					tt.wantOutput,
					stdout.String(),
				)
			}
		})
	}
}
