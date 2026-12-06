package fs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func resolveOperationPath(root, target string) (string, error) {
	if target == "" {
		return "", fmt.Errorf("target path cannot be empty")
	}

	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolve root path: %w", err)
	}

	rootInfo, err := os.Stat(absRoot)
	if err != nil {
		return "", fmt.Errorf("access root directory: %w", err)
	}

	if !rootInfo.IsDir() {
		return "", fmt.Errorf("root path is not a directory: %s", absRoot)
	}

	realRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return "", fmt.Errorf("resolve root symlinks: %w", err)
	}

	var absTarget string

	if filepath.IsAbs(target) {
		absTarget = filepath.Clean(target)
	} else {
		absTarget = filepath.Join(absRoot, target)
	}

	relative, err := filepath.Rel(absRoot, absTarget)
	if err != nil {
		return "", fmt.Errorf("resolve relative target path: %w", err)
	}

	if isOutsideRoot(relative) {
		return "", fmt.Errorf("target path is outside the project root")
	}

	if relative == "." {
		return "", fmt.Errorf("operation on project root is not allowed")
	}
	realTarget, err := resolveExistingPath(absTarget)
	if err != nil {
		return "", fmt.Errorf("resolve target symlinks: %w", err)
	}

	realRelative, err := filepath.Rel(realRoot, realTarget)
	if err != nil {
		return "", fmt.Errorf("check resolved target path: %w", err)
	}

	if isOutsideRoot(realRelative) {
		return "", fmt.Errorf("target resolves outside the project root")
	}

	if realRelative == "." {
		return "", fmt.Errorf("operation on project root is not allowed")
	}

	return realTarget, nil
}

func isOutsideRoot(relative string) bool {
	return relative == ".." || filepath.IsAbs(relative) || strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
func resolveExistingPath(target string) (string, error) {
	current := target

	var remaining []string

	for {
		resolved, err := filepath.EvalSymlinks(current)

		if err == nil {
			for i := len(remaining) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, remaining[i])
			}
			return filepath.Clean(resolved), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}

		info, lstatErr := os.Lstat(current)

		if lstatErr == nil && info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf(
				"cannot resolve dangling symbolic link %q: %w",
				current,
				err,
			)
		}

		if lstatErr != nil && !errors.Is(lstatErr, os.ErrNotExist) {
			return "", lstatErr
		}

		parent := filepath.Dir(current)

		if parent == current {
			return "", err
		}

		remaining = append(remaining, filepath.Base(current))
		current = parent
	}

}

func CreateFile(root, target string) error {
	absTarget, err := resolveOperationPath(root, target)
	if err != nil {
		return fmt.Errorf("resolve file path: %w", err)
	}

	file, err := os.OpenFile(absTarget, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return fmt.Errorf("create file %q: %w", absTarget, err)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("close create file %q: %w", absTarget, err)
	}

	return nil
}

func CreateDir(root, target string) error {
	absTarget, err := resolveOperationPath(root, target)
	if err != nil {
		return fmt.Errorf("resolve directory path: %w", err)
	}

	if err := os.Mkdir(absTarget, 0755); err != nil {
		return fmt.Errorf("create directory %q: %w", absTarget, err)
	}
	return nil
}

func DeleteFile(root, target string) error {
	absRoot, err := filepath.Abs(root)

	if err != nil {
		return fmt.Errorf("resolve root path: %w", err)
	}

	absTarget := target

	if !filepath.IsAbs(absTarget) {
		absTarget = filepath.Join(absRoot, absTarget)
	}

	absTarget = filepath.Clean(absTarget)

	info, err := os.Lstat(absTarget)

	if err != nil {
		return fmt.Errorf("inspect file %q: %w", absTarget, err)
	}

	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to delete symbolic link %q", absTarget)
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("target is not a directory, not a file: %s", absTarget)
	}

	resolved, err := resolveOperationPath(root, target)
	if err != nil {
		return fmt.Errorf("resolve file path: %w", err)
	}

	if err := os.Remove(resolved); err != nil {
		return fmt.Errorf("delete file %q: %w", resolved, err)
	}

	return nil
}

func DeleteDir(root, target string, recursive bool) error {
	absRoot, err := filepath.Abs(root)

	if err != nil {
		return fmt.Errorf("resolve root path: %w", err)
	}

	absTarget := target
	if !filepath.IsAbs(absTarget) {
		absTarget = filepath.Join(absRoot, absTarget)
	}

	absTarget = filepath.Clean(absTarget)

	info, err := os.Lstat(absTarget)
	if err != nil {
		return fmt.Errorf("inspect directory %q: %w", absTarget, err)
	}

	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to delete symbolic link %q", absTarget)
	}

	if !info.IsDir() {
		return fmt.Errorf("target is not a drectory: %s", absTarget)
	}

	resolved, err := resolveOperationPath(root, target)
	if err != nil {
		return fmt.Errorf("resolve directory path: %w", err)
	}

	if recursive {
		err = os.RemoveAll(resolved)
	} else {
		err = os.Remove(resolved)
	}

	if err != nil {
		return fmt.Errorf("delete directory %q: %w", resolved, err)
	}

	return nil
}

func EditFile(root, target, content string) error {
	absRoot, err := filepath.Abs(root)

	if err != nil {
		return fmt.Errorf("resolve root path: %w", err)
	}

	absTarget := target
	if !filepath.IsAbs(absTarget) {
		absTarget = filepath.Join(absRoot, absTarget)
	}
	absTarget = filepath.Clean(absTarget)

	info, err := os.Lstat(absTarget)
	if err != nil {
		return fmt.Errorf("inspect file %q: %w", absTarget, err)
	}

	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to edit symbolic link %q", absTarget)
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("target is not a regular file: %s", absTarget)
	}

	resolved, err := resolveOperationPath(root, target)
	if err != nil {
		return fmt.Errorf("resolve file path: %w", err)
	}

	file, err := os.OpenFile(resolved, os.O_WRONLY|os.O_TRUNC, 0)
	if err != nil {
		return fmt.Errorf("open file %q for editing %w", resolved, err)
	}

	_, writeErr := file.Write([]byte(content))
	closeErr := file.Close()

	if writeErr != nil {
		return fmt.Errorf("write file %q: %w", resolved, writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close file %q: %w", resolved, closeErr)
	}
	return nil
}

func RenameEntry(root, source, newName string) error {
	if newName == "" {
		return fmt.Errorf("new name cannot be empty")
	}

	if newName == "." || newName == ".." || strings.ContainsAny(newName, `/\`) || filepath.VolumeName(newName) != "" {
		return fmt.Errorf("new name must be a single file or directory name")
	}

	absRoot, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("resolve root path: %w", err)
	}

	lexicalSource := source
	if !filepath.IsAbs(lexicalSource) {
		lexicalSource = filepath.Join(absRoot, lexicalSource)
	}
	lexicalSource = filepath.Clean(lexicalSource)

	info, err := os.Lstat(lexicalSource)
	if err != nil {
		return fmt.Errorf("inspect source %q: %w", source, err)
	}

	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to rename symbolic link %q", source)
	}

	if !info.IsDir() && !info.Mode().IsRegular() {
		return fmt.Errorf("source is not a regular file or directory: %s", source)
	}

	resolvedSource, err := resolveOperationPath(root, source)
	if err != nil {
		return fmt.Errorf("resolve source path: %w", err)
	}

	destination := filepath.Join(filepath.Dir(resolvedSource), newName)

	resolvedDestination, err := resolveOperationPath(root, destination)
	if err != nil {
		return fmt.Errorf("resolve destination path: %w", err)
	}

	_, err = os.Lstat(resolvedDestination)
	if err == nil {
		return fmt.Errorf("destination already exists: %s", newName)
	}

	if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect destination %q: %w", newName, err)
	}

	if err := os.Rename(resolvedSource, resolvedDestination); err != nil {
		return fmt.Errorf("rename %q to %q: %w", source, newName, err)
	}

	return nil
}
