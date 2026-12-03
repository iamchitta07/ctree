package fs

import (
	"fmt"
	"os"
	"path/filepath"
)

func ExportTree(outputPath, content string) error {
	if outputPath == "" {
		return fmt.Errorf("output path cannont be empty")
	}

	absPath, err := filepath.Abs(outputPath)
	if err != nil {
		return fmt.Errorf("resolve output path: %w", err)
	}

	if err := os.WriteFile(absPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("write tree to %q: %w", absPath, err)
	}

	return nil
}
