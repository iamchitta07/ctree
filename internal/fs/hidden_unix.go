//go:build !windows

package fs

import (
	"path/filepath"
	"strings"
)

func isHiddenPlatform(path string) (bool, error) {
	name := filepath.Base(path) // It accepts a path and returns its last component (file or directory)

	return strings.HasPrefix(name, "."), nil
}
