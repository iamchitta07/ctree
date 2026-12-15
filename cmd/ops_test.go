package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func executeTestCommand(
	t *testing.T,
	commandArgs []string,
	commandFactory func(*rootConfig) *cobra.Command,
	root string,
) (string, error) {
	t.Helper()

	var output bytes.Buffer

	command := commandFactory(&rootConfig{path: root})
	command.SetArgs(commandArgs)
	command.SetOut(&output)

	err := command.Execute()

	return output.String(), err
}

func TestCreateFileCommand(t *testing.T) {
	root := t.TempDir()

	output, err := executeTestCommand(
		t,
		[]string{"file", "notes.txt"},
		func(cfg *rootConfig) *cobra.Command {
			return newCreateCmd(cfg)
		},
		root,
	)
	if err != nil {
		t.Fatalf("Command failed: %v", err)
	}

	if output == "" {
		t.Fatal("Expected success output")
	}

	if _, err := os.Stat(filepath.Join(root, "notes.txt")); err != nil {
		t.Fatalf("Expected file to exist: %v", err)
	}
}

func TestCreateFlagsSupportNestedPathsAndContent(t *testing.T) {
	root := t.TempDir()
	output, err := executeTestCommand(
		t,
		[]string{"--file", filepath.Join("nested", "notes.txt"), "--content", "hello"},
		func(cfg *rootConfig) *cobra.Command { return newCreateCmd(cfg) },
		root,
	)
	if err != nil {
		t.Fatalf("Create command failed: %v", err)
	}
	if output == "" {
		t.Fatal("Expected create confirmation")
	}
	content, err := os.ReadFile(filepath.Join(root, "nested", "notes.txt"))
	if err != nil {
		t.Fatalf("Read created file: %v", err)
	}
	if string(content) != "hello" {
		t.Fatalf("Created content = %q, want hello", content)
	}
}

func TestDeleteDryRunKeepsTarget(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "notes.txt")
	if err := os.WriteFile(target, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	output, err := executeTestCommand(
		t,
		[]string{"--dry-run", "notes.txt"},
		func(cfg *rootConfig) *cobra.Command { return newDeleteCmd(cfg) },
		root,
	)
	if err != nil {
		t.Fatalf("Delete dry-run failed: %v", err)
	}
	if !strings.Contains(output, "Would delete: notes.txt") {
		t.Fatalf("Unexpected dry-run output: %q", output)
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatalf("Dry-run removed the target: %v", err)
	}
}

func TestDeleteDryRunRejectsNonEmptyDirectoryWithoutRecursive(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "nonempty")
	if err := os.Mkdir(directory, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "child.txt"), []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := executeTestCommand(
		t,
		[]string{"--dry-run", "nonempty"},
		func(cfg *rootConfig) *cobra.Command { return newDeleteCmd(cfg) },
		root,
	)
	if err == nil {
		t.Fatal("Expected non-empty directory dry-run to require --recursive")
	}
	if _, err := os.Stat(filepath.Join(directory, "child.txt")); err != nil {
		t.Fatalf("Dry-run changed directory contents: %v", err)
	}
}

func TestDeleteFileCommand(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "notes.txt")

	if err := os.WriteFile(target, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := executeTestCommand(
		t,
		[]string{"file", "notes.txt"},
		func(cfg *rootConfig) *cobra.Command {
			return newDeleteCmd(cfg)
		},
		root,
	)
	if err != nil {
		t.Fatalf("Command failed: %v", err)
	}

	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("Expected file to be deleted, stat error = %v", err)
	}
}

func TestDeleteDirectoryRecursiveCommand(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "old-folder")

	if err := os.Mkdir(target, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "data.txt"), []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := executeTestCommand(
		t,
		[]string{"dir", "old-folder", "--recursive"},
		func(cfg *rootConfig) *cobra.Command {
			return newDeleteCmd(cfg)
		},
		root,
	)
	if err != nil {
		t.Fatalf("Command failed: %v", err)
	}

	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("Expected directory to be deleted, stat error = %v", err)
	}
}

func TestEditFileCommand(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "notes.txt")

	if err := os.WriteFile(target, []byte("old content"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := executeTestCommand(
		t,
		[]string{"notes.txt", "--content=updated content"},
		func(cfg *rootConfig) *cobra.Command {
			return newEditCmd(cfg)
		},
		root,
	)
	if err != nil {
		t.Fatalf("Command failed: %v", err)
	}

	content, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}

	if string(content) != "updated content" {
		t.Fatalf("Content = %q, want %q", content, "updated content")
	}
}

func TestEditFileCommandAllowsEmptyContent(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "notes.txt")

	if err := os.WriteFile(target, []byte("old content"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := executeTestCommand(
		t,
		[]string{"notes.txt", "--content="},
		func(cfg *rootConfig) *cobra.Command {
			return newEditCmd(cfg)
		},
		root,
	)
	if err != nil {
		t.Fatalf("Command failed: %v", err)
	}

	content, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}

	if len(content) != 0 {
		t.Fatalf("Expected empty file, got %q", content)
	}
}

func TestRenameFileCommand(t *testing.T) {
	root := t.TempDir()

	oldPath := filepath.Join(root, "old.txt")
	newPath := filepath.Join(root, "new.txt")

	if err := os.WriteFile(oldPath, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	output, err := executeTestCommand(
		t,
		[]string{"old.txt", "new.txt"},
		func(cfg *rootConfig) *cobra.Command {
			return newRenameCmd(cfg)
		},
		root,
	)

	if err != nil {
		t.Fatalf("Command failed: %v", err)
	}

	if output == "" {
		t.Fatal("Expected success output")
	}

	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Fatal("Old file should no longer exist")
	}

	if _, err := os.Stat(newPath); err != nil {
		t.Fatalf("Renamed file should exist: %v", err)
	}
}
