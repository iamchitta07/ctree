package fs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func ExportTree(outputPath, content string) error {
	if outputPath == "" {
		return fmt.Errorf("Output path cannont be empty")
	}

	absPath, err := filepath.Abs(outputPath)
	if err != nil {
		return fmt.Errorf("Resolve output path: %w", err)
	}

	if err := os.WriteFile(absPath, []byte(content), 0644); err != nil { // 0644: rw-r--r-- (Owner: Read & Write, Group: Read, Others: Read)
		return fmt.Errorf("Write tree to %q: %w", absPath, err)
	}

	return nil
}

func ExportTreeWithinRoot(rootPath, outputPath, content string) error {
	rootHandle, relative, err := openOperationRoot(rootPath, outputPath)
	if err != nil {
		return fmt.Errorf("resolve tree export path: %w", err)
	}
	defer rootHandle.Close()
	mode := os.FileMode(0644)
	if info, err := rootHandle.Lstat(relative); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return fmt.Errorf("tree export target is not a regular non-symlink file: %s", outputPath)
		}
		mode = info.Mode().Perm()
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect tree export target %q: %w", outputPath, err)
	}
	tempPath, file, err := createTempFile(rootHandle, relative, mode)
	if err != nil {
		return fmt.Errorf("prepare tree export: %w", err)
	}
	cleanup := func() { _ = rootHandle.Remove(tempPath) }
	if _, err := file.WriteString(content); err != nil {
		_ = file.Close()
		cleanup()
		return fmt.Errorf("write tree export %q: %w", outputPath, err)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		cleanup()
		return fmt.Errorf("sync tree export %q: %w", outputPath, err)
	}
	if err := file.Close(); err != nil {
		cleanup()
		return fmt.Errorf("close tree export %q: %w", outputPath, err)
	}
	if err := renameWithinRoot(rootHandle, rootPath, tempPath, relative); err != nil {
		cleanup()
		return fmt.Errorf("replace tree export %q: %w", outputPath, err)
	}
	return nil
}
