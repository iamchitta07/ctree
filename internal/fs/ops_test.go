package fs

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestOperationsRejectTraversal(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	target := filepath.Join(outside, "outside.txt")
	if err := os.WriteFile(target, []byte("safe"), 0644); err != nil {
		t.Fatal(err)
	}
	traversal := filepath.Join("..", filepath.Base(outside), "outside.txt")
	if err := CreateFile(root, traversal); err == nil {
		t.Fatal("CreateFile allowed traversal")
	}
	if err := EditFile(root, traversal, "unsafe"); err == nil {
		t.Fatal("EditFile allowed traversal")
	}
	if err := DeleteFile(root, traversal); err == nil {
		t.Fatal("DeleteFile allowed traversal")
	}
	if err := RenameEntry(root, traversal, "renamed.txt"); err == nil {
		t.Fatal("RenameEntry allowed traversal")
	}
	if _, err := ReadFile(root, traversal); err == nil {
		t.Fatal("ReadFile allowed traversal")
	}
	content, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "safe" {
		t.Fatalf("outside file changed to %q", content)
	}
}

func TestCreateFileAllowsInternalSymlink(t *testing.T) {
	root := t.TempDir()
	internal := filepath.Join(root, "internal")
	if err := os.Mkdir(internal, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(internal, filepath.Join(root, "shortcut")); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	if err := CreateFile(root, filepath.Join("shortcut", "main.go")); err != nil {
		t.Fatalf("CreateFile through an internal symlink failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(internal, "main.go")); err != nil {
		t.Fatalf("expected created file under the in-root symlink target: %v", err)
	}
}

func TestCreateFile(t *testing.T) {
	root := t.TempDir()

	t.Run("creates file", func(t *testing.T) {
		target := filepath.Join("src", "main.go")

		// Parent directory must already exist.
		if err := os.Mkdir(filepath.Join(root, "src"), 0755); err != nil {
			t.Fatal(err)
		}

		if err := CreateFile(root, target); err != nil {
			t.Fatalf("CreateFile() error = %v", err)
		}

		info, err := os.Stat(filepath.Join(root, target))
		if err != nil {
			t.Fatalf("created file not found: %v", err)
		}

		if info.IsDir() {
			t.Fatal("expected a file, got a directory")
		}
	})

	t.Run("rejects existing file", func(t *testing.T) {
		target := filepath.Join(root, "existing.txt")

		if err := os.WriteFile(target, []byte("preserve me"), 0644); err != nil {
			t.Fatal(err)
		}

		err := CreateFile(root, target)
		if err == nil {
			t.Fatal("expected error when file already exists")
		}

		content, err := os.ReadFile(target)
		if err != nil {
			t.Fatal(err)
		}

		if string(content) != "preserve me" {
			t.Fatal("existing file contents were modified")
		}
	})

	t.Run("rejects missing parent", func(t *testing.T) {
		err := CreateFile(root, filepath.Join("missing", "file.txt"))

		if err == nil {
			t.Fatal("expected error when parent directory is missing")
		}
	})
}

func TestCreateDir(t *testing.T) {
	root := t.TempDir()

	t.Run("creates directory", func(t *testing.T) {
		target := filepath.Join("src", "components")

		if err := os.Mkdir(filepath.Join(root, "src"), 0755); err != nil {
			t.Fatal(err)
		}

		if err := CreateDir(root, target); err != nil {
			t.Fatalf("CreateDir() error = %v", err)
		}

		info, err := os.Stat(filepath.Join(root, target))
		if err != nil {
			t.Fatalf("created directory not found: %v", err)
		}

		if !info.IsDir() {
			t.Fatal("expected a directory")
		}
	})

	t.Run("rejects existing directory", func(t *testing.T) {
		target := filepath.Join(root, "existing")

		if err := os.Mkdir(target, 0755); err != nil {
			t.Fatal(err)
		}

		if err := CreateDir(root, target); err == nil {
			t.Fatal("expected error when directory already exists")
		}
	})

	t.Run("rejects missing parent", func(t *testing.T) {
		err := CreateDir(root, filepath.Join("missing", "nested"))

		if err == nil {
			t.Fatal("expected error when parent directory is missing")
		}
	})
}

func TestDeleteFile(t *testing.T) {
	root := t.TempDir()

	target := filepath.Join(root, "test.txt")
	if err := os.WriteFile(target, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := DeleteFile(root, "test.txt"); err != nil {
		t.Fatalf("DeleteFile() error = %v", err)
	}

	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatal("expected file to be deleted")
	}
}

func TestDeleteFileRejectsDirectory(t *testing.T) {
	root := t.TempDir()

	if err := os.Mkdir(filepath.Join(root, "folder"), 0755); err != nil {
		t.Fatal(err)
	}

	if err := DeleteFile(root, "folder"); err == nil {
		t.Fatal("expected error when deleting a directory as a file")
	}
}

func TestDeleteDir(t *testing.T) {
	root := t.TempDir()

	dir := filepath.Join(root, "folder")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}

	if err := DeleteDir(root, "folder", false); err != nil {
		t.Fatalf("DeleteDir() error = %v", err)
	}

	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("expected directory to be deleted")
	}
}

func TestDeleteDirNonEmptyWithoutRecursive(t *testing.T) {
	root := t.TempDir()

	dir := filepath.Join(root, "folder")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}

	file := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(file, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := DeleteDir(root, "folder", false); err == nil {
		t.Fatal("expected error for non-empty directory")
	}
}

func TestDeleteDirRecursive(t *testing.T) {
	root := t.TempDir()

	dir := filepath.Join(root, "folder")
	if err := os.MkdirAll(filepath.Join(dir, "nested"), 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		filepath.Join(dir, "nested", "test.txt"),
		[]byte("hello"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	if err := DeleteDir(root, "folder", true); err != nil {
		t.Fatalf("DeleteDir() error = %v", err)
	}

	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("expected directory tree to be deleted")
	}
}

func TestDeleteRejectsProjectRoot(t *testing.T) {
	root := t.TempDir()

	if err := DeleteDir(root, ".", true); err == nil {
		t.Fatal("expected project root deletion to be rejected")
	}
}

func TestDeleteRejectsSymlink(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()

	externalFile := filepath.Join(outside, "important.txt")
	if err := os.WriteFile(externalFile, []byte("preserve"), 0644); err != nil {
		t.Fatal(err)
	}

	link := filepath.Join(root, "external-link")
	if err := os.Symlink(externalFile, link); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}

	if err := DeleteFile(root, "external-link"); err == nil {
		t.Fatal("expected symlink deletion to be rejected")
	}

	if _, err := os.Stat(externalFile); err != nil {
		t.Fatal("external target should remain untouched")
	}
}

func TestEditFile(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "notes.txt")

	if err := os.WriteFile(target, []byte("old content"), 0644); err != nil {
		t.Fatal(err)
	}

	err := EditFile(root, "notes.txt", "new content")
	if err != nil {
		t.Fatalf("EditFile() error = %v", err)
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != "new content" {
		t.Fatalf("content = %q, want %q", got, "new content")
	}
}

func TestEditFileRejectsBinaryData(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "image.bin")
	original := []byte{0x89, 'P', 'N', 'G', 0x00, 0x01}
	if err := os.WriteFile(target, original, 0644); err != nil {
		t.Fatal(err)
	}
	if err := EditFile(root, "image.bin", "text"); err == nil {
		t.Fatal("EditFile accepted binary content")
	}
	content, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(content, original) {
		t.Fatalf("binary file changed: %v", content)
	}
}

func TestEditFileRejectsMissingFile(t *testing.T) {
	root := t.TempDir()

	err := EditFile(root, "missing.txt", "content")
	if err == nil {
		t.Fatal("expected an error for a missing file")
	}
}

func TestEditFileRejectsDirectory(t *testing.T) {
	root := t.TempDir()

	if err := os.Mkdir(filepath.Join(root, "folder"), 0755); err != nil {
		t.Fatal(err)
	}

	err := EditFile(root, "folder", "content")
	if err == nil {
		t.Fatal("expected an error when editing a directory")
	}
}

func TestEditFileRejectsProjectRoot(t *testing.T) {
	root := t.TempDir()

	err := EditFile(root, ".", "content")
	if err == nil {
		t.Fatal("expected an error when editing the project root")
	}
}

func TestRenameFile(t *testing.T) {
	root := t.TempDir()

	oldPath := filepath.Join(root, "old.txt")
	newPath := filepath.Join(root, "new.txt")

	if err := os.WriteFile(oldPath, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := RenameEntry(root, "old.txt", "new.txt"); err != nil {
		t.Fatalf("RenameEntry() error = %v", err)
	}

	if _, err := os.Stat(oldPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("old file should no longer exist")
	}

	content, err := os.ReadFile(newPath)
	if err != nil {
		t.Fatal(err)
	}

	if string(content) != "hello" {
		t.Fatalf("content = %q, want %q", content, "hello")
	}
}

func TestRenameDirectory(t *testing.T) {
	root := t.TempDir()

	oldPath := filepath.Join(root, "old-folder")
	newPath := filepath.Join(root, "new-folder")

	if err := os.Mkdir(oldPath, 0755); err != nil {
		t.Fatal(err)
	}

	if err := RenameEntry(root, "old-folder", "new-folder"); err != nil {
		t.Fatalf("RenameEntry() error = %v", err)
	}

	if _, err := os.Stat(oldPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("old directory should no longer exist")
	}

	info, err := os.Stat(newPath)
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsDir() {
		t.Fatal("renamed entry should be a directory")
	}
}

func TestRenameRejectsExistingDestination(t *testing.T) {
	root := t.TempDir()

	for _, name := range []string{"old.txt", "new.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
	}

	err := RenameEntry(root, "old.txt", "new.txt")
	if err == nil {
		t.Fatal("expected error when destination already exists")
	}
}

func TestRenameRejectsInvalidNewName(t *testing.T) {
	root := t.TempDir()

	if err := os.WriteFile(filepath.Join(root, "old.txt"), nil, 0644); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"", ".", "..", "folder/new.txt", `folder\new.txt`} {
		t.Run(name, func(t *testing.T) {
			if err := RenameEntry(root, "old.txt", name); err == nil {
				t.Fatalf("expected error for new name %q", name)
			}
		})
	}
}

func TestRenameRejectsProjectRoot(t *testing.T) {
	root := t.TempDir()

	err := RenameEntry(root, ".", "renamed")
	if err == nil {
		t.Fatal("expected error when renaming project root")
	}
}

func TestReadFile(t *testing.T) {
	t.Run("reads existing file", func(t *testing.T) {
		root := t.TempDir()
		expected := "hello from ctree"

		err := os.WriteFile(
			filepath.Join(root, "hello.txt"),
			[]byte(expected),
			0644,
		)
		if err != nil {
			t.Fatal(err)
		}

		content, err := ReadFile(root, "hello.txt")
		if err != nil {
			t.Fatalf("ReadFile() error = %v", err)
		}

		if string(content) != expected {
			t.Errorf("ReadFile() = %q, want %q", content, expected)
		}
	})

	t.Run("rejects missing file", func(t *testing.T) {
		root := t.TempDir()

		_, err := ReadFile(root, "missing.txt")
		if err == nil {
			t.Fatal("expected error for missing file")
		}
	})

	t.Run("rejects directory", func(t *testing.T) {
		root := t.TempDir()

		if err := os.Mkdir(filepath.Join(root, "folder"), 0755); err != nil {
			t.Fatal(err)
		}

		_, err := ReadFile(root, "folder")
		if err == nil {
			t.Fatal("expected error when reading directory")
		}
	})

	t.Run("rejects path outside root", func(t *testing.T) {
		root := t.TempDir()

		_, err := ReadFile(root, "../outside.txt")
		if err == nil {
			t.Fatal("expected error for path outside root")
		}
	})
}

func TestReadFileRejectsSymlink(t *testing.T) {
	root := t.TempDir()

	target := filepath.Join(root, "original.txt")
	link := filepath.Join(root, "link.txt")

	if err := os.WriteFile(target, []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}

	_, err := ReadFile(root, "link.txt")
	if err == nil {
		t.Fatal("expected symbolic link to be rejected")
	}
}

func TestCreateOptions(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join("nested", "notes.txt")
	if err := CreateFileWithOptions(root, path, false, true, "initial"); err != nil {
		t.Fatalf("CreateFileWithOptions() error = %v", err)
	}
	content, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "initial" {
		t.Fatalf("content = %q, want initial", content)
	}
	if err := CreateFileWithOptions(root, path, false, true, "ignored"); err == nil {
		t.Fatal("expected existing destination to be rejected without force")
	}
	if err := CreateFileWithOptions(root, path, true, true, "replaced"); err != nil {
		t.Fatalf("force overwrite failed: %v", err)
	}
	content, err = os.ReadFile(filepath.Join(root, path))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "replaced" {
		t.Fatalf("overwritten content = %q, want replaced", content)
	}
	if err := CreateFileWithOptions(root, filepath.Join("missing", "file"), false, false, ""); err == nil {
		t.Fatal("expected missing parent to fail when parent creation is disabled")
	}
}

func TestCreateDirAll(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join("nested", "deeper")
	if err := CreateDirAll(root, path); err != nil {
		t.Fatalf("CreateDirAll() error = %v", err)
	}
	info, err := os.Stat(filepath.Join(root, path))
	if err != nil || !info.IsDir() {
		t.Fatalf("expected directory to exist, info=%v err=%v", info, err)
	}
}

func TestOperationsRejectSymlinkedParentEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	target := filepath.Join(outside, "victim.txt")
	if err := os.WriteFile(target, []byte("safe"), 0644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "outside")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	linkedTarget := filepath.Join("outside", "victim.txt")
	if err := EditFile(root, linkedTarget, "changed"); err == nil {
		t.Fatal("EditFile followed a symlinked parent outside the root")
	}
	if _, err := ReadFile(root, linkedTarget); err == nil {
		t.Fatal("ReadFile followed a symlinked parent outside the root")
	}
	if err := DeleteFile(root, linkedTarget); err == nil {
		t.Fatal("DeleteFile followed a symlinked parent outside the root")
	}
	if err := RenameEntry(root, linkedTarget, "renamed.txt"); err == nil {
		t.Fatal("RenameEntry followed a symlinked parent outside the root")
	}
	content, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "safe" {
		t.Fatalf("outside target changed to %q", content)
	}
}
