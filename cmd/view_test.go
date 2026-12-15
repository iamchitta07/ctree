package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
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
		t.Fatalf("Unexpected error: %v", err)
	}

	if !bytes.Equal(output.Bytes(), expected) {
		t.Errorf("Unexpected output:\ngot:  %q\nwant: %q", output.Bytes(), expected)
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
				t.Fatal("Expected argument validation error")
			}
		})
	}
}

func TestViewCmdMissingFile(t *testing.T) {
	cmd := newViewCmd(&rootConfig{path: t.TempDir()})
	cmd.SetArgs([]string{"missing.txt"})

	if err := cmd.Execute(); err == nil {
		t.Fatal("Expected an error for a missing file")
	}
}

func TestViewLineSelection(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "lines.txt"), []byte("one\ntwo\nthree\nfour\n"), 0644); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "head", args: []string{"lines.txt", "--head", "2"}, want: "one\ntwo\n"},
		{name: "tail", args: []string{"lines.txt", "--tail", "2"}, want: "three\nfour\n"},
		{name: "numbered range", args: []string{"lines.txt", "--lines", "2:3", "--line-numbers"}, want: "     2\ttwo\n     3\tthree\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			command := newViewCmd(&rootConfig{path: root})
			var output bytes.Buffer
			command.SetOut(&output)
			command.SetArgs(tt.args)
			if err := command.Execute(); err != nil {
				t.Fatalf("View command failed: %v", err)
			}
			if output.String() != tt.want {
				t.Fatalf("Output = %q, want %q", output.String(), tt.want)
			}
		})
	}
}

func TestViewBinaryReportsMetadata(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "binary.dat"), []byte{0, 1, 2, 3}, 0644); err != nil {
		t.Fatal(err)
	}
	command := newViewCmd(&rootConfig{path: root})
	var output bytes.Buffer
	command.SetOut(&output)
	command.SetArgs([]string{"binary.dat"})
	if err := command.Execute(); err != nil {
		t.Fatalf("View command failed: %v", err)
	}
	if !strings.Contains(output.String(), "Binary file: binary.dat (4 bytes") {
		t.Fatalf("Binary metadata missing: %q", output.String())
	}
}
