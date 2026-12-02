//go:build !windows

package fs

import (
	"path/filepath"
	"strings"
)

func isHiddenPlatform(path string) (bool, error) {
	name := filepath.Base(path)

	return strings.HasPrefix(name, "."), nil
}
