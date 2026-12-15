package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestViewCmd(t *testing.T) {
	root := t.TempDir()

	expected := []byte("Hello from ctree!\nSecond line.")
	filePath := filepath.Join(root, "sample.txt")

	if err := os.WriteFile(filePath, expected, 0644); err != nil {
		t.Fatal(err)
	}

	cmd := newViewCmd(&rootConfig{path: root})

	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetArgs([]string{"sample.txt"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !bytes.Equal(output.Bytes(), expected) {
		t.Errorf("unexpected output:\ngot:  %q\nwant: %q", output.Bytes(), expected)
	}
}

func TestViewCmdInvalidArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "missing path", args: []string{}},
		{name: "extra argument", args: []string{"file.txt", "extra"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := newViewCmd(&rootConfig{path: t.TempDir()})
			cmd.SetArgs(tt.args)

			if err := cmd.Execute(); err == nil {
				t.Fatal("expected argument validation error")
			}
		})
	}
}

func TestViewCmdMissingFile(t *testing.T) {
	cmd := newViewCmd(&rootConfig{path: t.TempDir()})
	cmd.SetArgs([]string{"missing.txt"})

	if err := cmd.Execute(); err == nil {
		t.Fatal("expected an error for a missing file")
	}
}
