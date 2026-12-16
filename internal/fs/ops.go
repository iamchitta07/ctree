package fs

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"
)

func openOperationRoot(root, target string) (*os.Root, string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, "", fmt.Errorf("resolve root path: %w", err)
	}
	absTarget := target
	if !filepath.IsAbs(absTarget) {
		absTarget = filepath.Join(absRoot, target)
	}
	absTarget = filepath.Clean(absTarget)
	relative, err := filepath.Rel(absRoot, absTarget)
	if err != nil {
		return nil, "", fmt.Errorf("resolve target path: %w", err)
	}
	if isOutsideRoot(relative) {
		return nil, "", fmt.Errorf("target path is outside the project root")
	}
	if relative == "." {
		return nil, "", fmt.Errorf("operation on project root is not allowed")
	}
	rootHandle, err := os.OpenRoot(absRoot)
	if err != nil {
		return nil, "", fmt.Errorf("open project root %q: %w", absRoot, err)
	}
	return rootHandle, relative, nil
}

func createTempFile(root *os.Root, target string, mode os.FileMode) (string, *os.File, error) {
	for range 10 {
		var suffix [8]byte
		if _, err := rand.Read(suffix[:]); err != nil {
			return "", nil, fmt.Errorf("generate temporary filename: %w", err)
		}
		name := "." + filepath.Base(target) + ".ctree-" + hex.EncodeToString(suffix[:])
		tempPath := filepath.Join(filepath.Dir(target), name)
		file, err := root.OpenFile(tempPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if err == nil {
			return tempPath, file, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return "", nil, fmt.Errorf("create temporary file: %w", err)
		}
	}
	return "", nil, fmt.Errorf("create temporary file: too many name collisions")
}

func isBinaryFile(file *os.File) (bool, error) {
	sample, err := io.ReadAll(io.LimitReader(file, 512))
	if err != nil {
		return false, err
	}
	if IsBinary(sample) {
		return true, nil
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return false, err
	}
	reader := bufio.NewReader(file)
	for {
		r, size, err := reader.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			return false, err
		}
		if r == 0 || r == utf8.RuneError && size == 1 {
			return true, nil
		}
	}
	return false, nil
}

func renameWithinRoot(root *os.Root, rootPath, oldPath, newPath string) error {
	if err := root.Rename(oldPath, newPath); err == nil || runtime.GOOS != "windows" {
		return err
	}

	// Some Windows filesystems do not support the handle-relative rename used by
	// os.Root. The relative paths have already been checked and remain rooted.
	absRoot, err := filepath.Abs(rootPath)
	if err != nil {
		return fmt.Errorf("resolve root for rename fallback: %w", err)
	}
	return os.Rename(filepath.Join(absRoot, oldPath), filepath.Join(absRoot, newPath))
}

func isOutsideRoot(relative string) bool {
	return relative == ".." || filepath.IsAbs(relative) || strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func CreateFile(root, target string) error {
	return CreateFileWithOptions(root, target, false, false, "")
}

func CreateFileWithOptions(root, target string, force, createParents bool, content string) error {
	rootHandle, relative, err := openOperationRoot(root, target)
	if err != nil {
		return fmt.Errorf("Resolve file path: %w", err)
	}
	defer rootHandle.Close()
	if createParents {
		if err := rootHandle.MkdirAll(filepath.Dir(relative), 0755); err != nil {
			return fmt.Errorf("Create parent directories for %q: %w", target, err)
		}
	}
	if force {
		info, err := rootHandle.Lstat(relative)
		if err == nil && info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to overwrite symbolic link %q", target)
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("inspect existing target %q: %w", target, err)
		}
	}

	flags := os.O_WRONLY | os.O_CREATE | os.O_EXCL
	if force {
		flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	}
	file, err := rootHandle.OpenFile(relative, flags, 0644)
	if err != nil {
		return fmt.Errorf("Create file %q: %w", target, err)
	}
	if content != "" {
		if _, err := file.WriteString(content); err != nil {
			_ = file.Close()
			return fmt.Errorf("Write initial content to %q: %w", target, err)
		}
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("Close create file %q: %w", target, err)
	}

	return nil
}

func EnsureFile(root, target string) error {
	if _, _, err := OpenRegularFile(root, target); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := CreateFileWithOptions(root, target, false, true, ""); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	_, _, err := OpenRegularFile(root, target)
	return err
}

func CreateDir(root, target string) error {
	rootHandle, relative, err := openOperationRoot(root, target)
	if err != nil {
		return fmt.Errorf("Resolve directory path: %w", err)
	}
	defer rootHandle.Close()

	if err := rootHandle.Mkdir(relative, 0755); err != nil {
		return fmt.Errorf("Create directory %q: %w", target, err)
	}
	return nil
}

func CreateDirAll(root, target string) error {
	rootHandle, relative, err := openOperationRoot(root, target)
	if err != nil {
		return fmt.Errorf("Resolve directory path: %w", err)
	}
	defer rootHandle.Close()
	if info, err := rootHandle.Lstat(relative); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to use symbolic link as directory %q", target)
		}
		if !info.IsDir() {
			return fmt.Errorf("target exists and is not a directory: %s", target)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect directory target %q: %w", target, err)
	}
	if err := rootHandle.MkdirAll(relative, 0755); err != nil {
		return fmt.Errorf("Create directories %q: %w", target, err)
	}
	return nil
}

func InspectDeleteTarget(root, target string) (bool, error) {
	rootHandle, relative, err := openOperationRoot(root, target)
	if err != nil {
		return false, fmt.Errorf("Resolve delete path: %w", err)
	}
	defer rootHandle.Close()
	info, err := rootHandle.Lstat(relative)
	if err != nil {
		return false, fmt.Errorf("Inspect delete target %q: %w", target, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return false, fmt.Errorf("refusing to delete symbolic link %q", target)
	}
	if !info.IsDir() && !info.Mode().IsRegular() {
		return false, fmt.Errorf("delete target is not a regular file or directory: %s", target)
	}
	return info.IsDir(), nil
}

func DirectoryIsEmpty(root, target string) (bool, error) {
	rootHandle, relative, err := openOperationRoot(root, target)
	if err != nil {
		return false, fmt.Errorf("resolve directory path: %w", err)
	}
	defer rootHandle.Close()
	info, err := rootHandle.Lstat(relative)
	if err != nil {
		return false, fmt.Errorf("inspect directory %q: %w", target, err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return false, fmt.Errorf("target is not a regular non-symlink directory: %s", target)
	}
	directory, err := rootHandle.Open(relative)
	if err != nil {
		return false, fmt.Errorf("open directory %q: %w", target, err)
	}
	defer directory.Close()
	entries, err := directory.ReadDir(1)
	if len(entries) > 0 {
		return false, nil
	}
	if err == io.EOF {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("read directory %q: %w", target, err)
	}
	return len(entries) == 0, nil
}

func DeleteFile(root, target string) error {
	rootHandle, relative, err := openOperationRoot(root, target)
	if err != nil {
		return fmt.Errorf("Resolve file path: %w", err)
	}
	defer rootHandle.Close()
	info, err := rootHandle.Lstat(relative)
	if err != nil {
		return fmt.Errorf("Inspect file %q: %w", target, err)
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("Target is not a regular file: %s", target)
	}

	if err := rootHandle.Remove(relative); err != nil {
		return fmt.Errorf("Delete file %q: %w", target, err)
	}

	return nil
}

func DeleteDir(root, target string, recursive bool) error {
	rootHandle, relative, err := openOperationRoot(root, target)
	if err != nil {
		return fmt.Errorf("Resolve directory path: %w", err)
	}
	defer rootHandle.Close()
	info, err := rootHandle.Lstat(relative)
	if err != nil {
		return fmt.Errorf("Inspect directory %q: %w", target, err)
	}

	if !info.IsDir() {
		return fmt.Errorf("Target is not a directory: %s", target)
	}

	if recursive {
		err = rootHandle.RemoveAll(relative)
	} else {
		err = rootHandle.Remove(relative)
	}

	if err != nil {
		return fmt.Errorf("Delete directory %q: %w", target, err)
	}

	return nil
}

func EditFile(root, target, content string) error {
	rootHandle, relative, err := openOperationRoot(root, target)
	if err != nil {
		return fmt.Errorf("Resolve file path: %w", err)
	}
	defer rootHandle.Close()
	info, err := rootHandle.Lstat(relative)
	if err != nil {
		return fmt.Errorf("Inspect file %q: %w", target, err)
	}

	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("Refusing to edit symbolic link %q", target)
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("Target is not a regular file: %s", target)
	}
	probe, err := rootHandle.Open(relative)
	if err != nil {
		return fmt.Errorf("Open file %q for binary check: %w", target, err)
	}
	binary, readErr := isBinaryFile(probe)
	closeErr := probe.Close()
	if readErr != nil {
		return fmt.Errorf("Read file %q for binary check: %w", target, readErr)
	}
	if closeErr != nil {
		return fmt.Errorf("Close file %q after binary check: %w", target, closeErr)
	}
	if binary {
		return fmt.Errorf("refusing to edit binary file %q", target)
	}

	tempPath, file, err := createTempFile(rootHandle, relative, info.Mode().Perm())
	if err != nil {
		return fmt.Errorf("Prepare file save %q: %w", target, err)
	}
	cleanup := func() { _ = rootHandle.Remove(tempPath) }
	if _, err := file.WriteString(content); err != nil {
		_ = file.Close()
		cleanup()
		return fmt.Errorf("Write file %q: %w", target, err)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		cleanup()
		return fmt.Errorf("Sync file %q: %w", target, err)
	}
	if err := file.Close(); err != nil {
		cleanup()
		return fmt.Errorf("Close file %q: %w", target, err)
	}
	if err := renameWithinRoot(rootHandle, root, tempPath, relative); err != nil {
		cleanup()
		return fmt.Errorf("Replace file %q: %w", target, err)
	}
	return nil
}

func EditFileInPlace(root, target, content string) error {
	rootHandle, relative, err := openOperationRoot(root, target)
	if err != nil {
		return fmt.Errorf("resolve file path: %w", err)
	}
	defer rootHandle.Close()
	info, err := rootHandle.Lstat(relative)
	if err != nil {
		return fmt.Errorf("inspect file %q: %w", target, err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return fmt.Errorf("target is not a regular non-symlink file: %s", target)
	}
	probe, err := rootHandle.Open(relative)
	if err != nil {
		return fmt.Errorf("open file %q for binary check: %w", target, err)
	}
	binary, readErr := isBinaryFile(probe)
	closeErr := probe.Close()
	if readErr != nil {
		return fmt.Errorf("read file %q for binary check: %w", target, readErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close file %q after binary check: %w", target, closeErr)
	}
	if binary {
		return fmt.Errorf("refusing to edit binary file %q", target)
	}
	file, err := rootHandle.OpenFile(relative, os.O_WRONLY|os.O_TRUNC, 0)
	if err != nil {
		return fmt.Errorf("open file %q for editing: %w", target, err)
	}
	if _, err := file.WriteString(content); err != nil {
		_ = file.Close()
		return fmt.Errorf("write file %q: %w", target, err)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return fmt.Errorf("sync file %q: %w", target, err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close file %q: %w", target, err)
	}
	return nil
}

func RenameEntry(root, source, newName string) error {
	if newName == "" {
		return fmt.Errorf("New name cannot be empty")
	}

	if newName == "." || newName == ".." || strings.ContainsAny(newName, `/\`) || filepath.VolumeName(newName) != "" {
		return fmt.Errorf("New name must be a single file or directory name")
	}

	rootHandle, relativeSource, err := openOperationRoot(root, source)
	if err != nil {
		return fmt.Errorf("Resolve source path: %w", err)
	}
	defer rootHandle.Close()
	info, err := rootHandle.Lstat(relativeSource)
	if err != nil {
		return fmt.Errorf("Inspect source %q: %w", source, err)
	}

	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("Refusing to rename symbolic link %q", source)
	}

	if !info.IsDir() && !info.Mode().IsRegular() {
		return fmt.Errorf("Source is not a regular file or directory: %s", source)
	}

	relativeDestination := filepath.Join(filepath.Dir(relativeSource), newName)
	if relativeDestination == "." || isOutsideRoot(relativeDestination) {
		return fmt.Errorf("destination path is outside the project root")
	}
	_, err = rootHandle.Lstat(relativeDestination)
	if err == nil {
		return fmt.Errorf("Destination already exists: %s", newName)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("Inspect destination %q: %w", newName, err)
	}
	if err := renameWithinRoot(rootHandle, root, relativeSource, relativeDestination); err != nil {
		return fmt.Errorf("Rename %q to %q: %w", source, newName, err)
	}
	return nil
}

func ReadFile(root, target string) ([]byte, error) {
	file, _, err := OpenRegularFile(root, target)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	content, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("Read file: %w", err)
	}
	return content, nil
}

func IsBinary(content []byte) bool {
	if bytes.IndexByte(content, 0) >= 0 || !utf8.Valid(content) {
		return true
	}
	return !strings.HasPrefix(http.DetectContentType(content), "text/")
}

type FileContentInfo struct {
	Size     int64
	MIMEType string
	Binary   bool
}

func ReadTextFile(root, target string, maxBytes int64) ([]byte, FileContentInfo, error) {
	if maxBytes <= 0 {
		return nil, FileContentInfo{}, fmt.Errorf("maximum file size must be positive")
	}
	file, info, err := OpenRegularFile(root, target)
	if err != nil {
		return nil, FileContentInfo{}, err
	}
	defer file.Close()
	sample, err := io.ReadAll(io.LimitReader(file, 512))
	if err != nil {
		return nil, FileContentInfo{}, fmt.Errorf("inspect file content: %w", err)
	}
	metadata := FileContentInfo{Size: info.Size(), MIMEType: http.DetectContentType(sample), Binary: IsBinary(sample)}
	if metadata.Binary {
		return nil, metadata, fmt.Errorf("refusing to read binary file (%s)", metadata.MIMEType)
	}
	if metadata.Size > maxBytes {
		return nil, metadata, fmt.Errorf("file size %d exceeds the %d-byte limit", metadata.Size, maxBytes)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, metadata, fmt.Errorf("rewind file: %w", err)
	}
	content, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return nil, metadata, fmt.Errorf("read file: %w", err)
	}
	if int64(len(content)) > maxBytes {
		return nil, metadata, fmt.Errorf("file grew beyond the %d-byte limit while reading", maxBytes)
	}
	if IsBinary(content) {
		metadata.Binary = true
		return nil, metadata, fmt.Errorf("refusing to read binary file (%s)", metadata.MIMEType)
	}
	return content, metadata, nil
}

func OpenRegularFile(root, target string) (*os.File, os.FileInfo, error) {
	rootHandle, relative, err := openOperationRoot(root, target)
	if err != nil {
		return nil, nil, fmt.Errorf("resolve file path: %w", err)
	}
	defer rootHandle.Close()
	info, err := rootHandle.Lstat(relative)
	if err != nil {
		return nil, nil, fmt.Errorf("inspect file %q: %w", target, err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, nil, fmt.Errorf("target is not a regular non-symlink file: %s", target)
	}
	file, err := rootHandle.Open(relative)
	if err != nil {
		return nil, nil, fmt.Errorf("open file %q: %w", target, err)
	}
	openedInfo, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, nil, fmt.Errorf("inspect opened file %q: %w", target, err)
	}
	if !openedInfo.Mode().IsRegular() {
		_ = file.Close()
		return nil, nil, fmt.Errorf("target is not a regular file: %s", target)
	}
	return file, openedInfo, nil
}
