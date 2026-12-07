//go:build windows

package fs

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func isHiddenPlatform(path string) (bool, error) {
	// Applying the common dot-prefix convention on every platform
	name := filepath.Base(path) // It accepts a path and returns its last component (file or directory)
	if strings.HasPrefix(name, ".") {
		return true, nil
	}

	info, err := os.Stat(path) // Retrieves information (metadata) about a file or directory
	if err != nil {
		return false, err
	}

	data, ok := info.Sys().(*syscall.Win32FileAttributeData)
	if !ok {
		return false, nil
	}

	return data.FileAttributes&syscall.FILE_ATTRIBUTE_HIDDEN != 0, nil
}
