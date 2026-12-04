package fs

import (
	"fmt"
	stdfs "io/fs"
	"os"
	"path/filepath"
	"strings"
)

type FindOptions struct {
	Root          string
	Pattern       string
	IncludeHidden bool
	Excludes      []string
}

type FindResult struct {
	Name      string
	Path      string
	IsDir     bool
	IsSymlink bool
}

func Find(opts FindOptions) ([]FindResult, error) {
	if opts.Pattern == "" {
		return nil, fmt.Errorf("search pattern cannot be empty")
	}

	pattern := strings.ToLower(opts.Pattern)

	if _, err := filepath.Match(pattern, ""); err != nil {
		return nil, fmt.Errorf("invalid search pattern %q: %w", opts.Pattern, err)
	}

	if err := validateExcludePatterns(opts.Excludes); err != nil {
		return nil, err
	}

	root, err := filepath.Abs(opts.Root)
	if err != nil {
		return nil, fmt.Errorf("resolve search root: %w", err)
	}

	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("access search root %q: %w", root, err)
	}

	if !info.IsDir() {
		return nil, fmt.Errorf("search root %q is not a directory", root)
	}

	var results []FindResult

	err = filepath.WalkDir(root, func(path string, entry stdfs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("walk %q: %w", path, walkErr)
		}

		if path == root {
			return nil
		}

		if !opts.IncludeHidden {
			hidden, err := isHidden(path)
			if err != nil {
				return fmt.Errorf("check hidden entry %q: %w", path, err)
			}

			if hidden {
				if entry.IsDir() {
					return stdfs.SkipDir
				}
				return nil
			}
		}

		exlcuded, err := isExcluded(entry.Name(), opts.Excludes)
		if err != nil {
			return err
		}

		if exlcuded {
			if entry.IsDir() {
				return stdfs.SkipDir
			}
			return nil
		}

		matched, err := filepath.Match(pattern, strings.ToLower(entry.Name()))

		if err != nil {
			return fmt.Errorf("match pattern against %q: %w", entry.Name(), err)
		}

		if matched {
			results = append(results, FindResult{
				Name:      entry.Name(),
				Path:      path,
				IsDir:     entry.IsDir(),
				IsSymlink: entry.Type()&stdfs.ModeSymlink != 0,
			})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("find entries: %w", err)
	}
	return results, nil
}
