package fs

import (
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
