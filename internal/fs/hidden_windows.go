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
	name := filepath.Base(path)
	if strings.HasPrefix(name, ".") {
		return true, nil
	}

	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}

	data, ok := info.Sys().(*syscall.Win32FileAttributeData)
	if !ok {
		return false, nil
	}

	return data.FileAttributes&syscall.FILE_ATTRIBUTE_HIDDEN != 0, nil
}
