package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestRootWithoutTerminalShowsHelp(t *testing.T) {
	root := newRootCmd()
	var stdout, stderr bytes.Buffer
	root.SetIn(strings.NewReader(""))
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs(nil)

	if err := root.Execute(); err != nil {
		t.Fatalf("Root command failed: %v", err)
	}
	if !strings.Contains(stdout.String(), "Usage:") || !strings.Contains(stdout.String(), "find") {
		t.Fatalf("Expected root help for non-terminal input, got:\n%s", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("Expected no stderr output, got %q", stderr.String())
	}
}

func TestInvalidFlagsAndArgumentsAreUsageErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "Unknown flag", args: []string{"tree", "--bad-flag"}},
		{name: "Missing argument", args: []string{"view"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := newRootCmd()
			root.SetArgs(tt.args)
			if err := root.Execute(); err == nil || !IsUsageError(err) {
				t.Fatalf("Error = %v, want a usage error", err)
			}
		})
	}
}
