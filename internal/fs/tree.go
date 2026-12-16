package fs

import (
	"errors"
	"fmt"
	"io"
	stdfs "io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

type Node struct {
	Name      string
	Path      string
	IsDir     bool
	IsSymlink bool
	Error     string
	Children  []*Node
	Size      int64
	HasSize   bool
	SizeError string
}

type Tree struct {
	Root *Node
}

type TreeOptions struct {
	Root          string
	Depth         int
	Excludes      []string
	IncludeHidden bool
	DirsOnly      bool
	ShowSize      bool
	GitIgnore     bool
}

func directoryDepth(root, path string) (int, error) {
	relativePath, err := filepath.Rel(root, path) // Returns the relative path between root and path
	if err != nil {                               // No path between root and path
		return 0, fmt.Errorf("Failed to get relative path: %w", err)
	}

	if relativePath == "." {
		return 0, nil
	}

	return len(strings.Split(relativePath, string(filepath.Separator))), nil
}

func recordWalkError(path, root string, walkErr error, nodes map[string]*Node) error {
	if path == root {
		return fmt.Errorf("Cannot access root directory %q: %w", root, walkErr)
	}

	if node, ok := nodes[path]; ok {
		node.Error = walkErr.Error()
		return nil
	}

	node := &Node{
		Name:  filepath.Base(path),
		Path:  path,
		Error: walkErr.Error(),
	}

	parentPath := filepath.Dir(path) // Returns parent(directory) of the current file or directory
	parent, ok := nodes[parentPath]
	if !ok {
		return fmt.Errorf("Cannot attach inaccessible entry %q: parent %q not found: %w", path, parentPath, walkErr)
	}

	parent.Children = append(parent.Children, node)
	nodes[path] = node

	return nil
}

func validateExcludePatterns(patterns []string) error {
	for _, pattern := range patterns {
		if pattern == "" {
			return fmt.Errorf("Exclude pattern cannot be empty")
		}

		if _, err := filepath.Match(pattern, ""); err != nil { // Check valid glob syntax, if the pattern contains invalid glob syntax, return an error
			return fmt.Errorf("Invalid exclude pattern %q: %w", pattern, err)
		}
	}

	return nil
}

func isExcluded(name string, patterns []string) (bool, error) {
	for _, pattern := range patterns {
		matched, err := filepath.Match(pattern, name) // Checks that the file/ dir is in excludes list using glob pattern
		if err != nil {
			return false, fmt.Errorf("Match exclude pattern %q against %q: %w", pattern, name, err)
		}

		if matched {
			return true, nil
		}
	}
	return false, nil
}

func readGitIgnore(root string) ([]string, error) {
	file, _, err := OpenRegularFile(root, ".gitignore")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("open .gitignore: %w", err)
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, 1024*1024+1))
	if err != nil {
		return nil, fmt.Errorf("read .gitignore: %w", err)
	}
	if len(content) > 1024*1024 {
		return nil, fmt.Errorf(".gitignore exceeds the 1 MiB size limit")
	}
	var patterns []string
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		pattern := strings.TrimPrefix(line, "!")
		pattern = strings.TrimSuffix(pattern, "/")
		pattern = strings.TrimPrefix(pattern, "/")
		if pattern == "" {
			return nil, fmt.Errorf("invalid .gitignore pattern %q", line)
		}
		if _, err := path.Match(pattern, ""); err != nil {
			return nil, fmt.Errorf("invalid .gitignore pattern %q: %w", line, err)
		}
		patterns = append(patterns, line)
	}
	return patterns, nil
}

func isGitIgnored(root, fullPath string, isDir bool, patterns []string) (bool, error) {
	relative, err := filepath.Rel(root, fullPath)
	if err != nil {
		return false, fmt.Errorf("resolve .gitignore path: %w", err)
	}
	relative = filepath.ToSlash(relative)
	ignored := false
	for _, rule := range patterns {
		negated := strings.HasPrefix(rule, "!")
		pattern := strings.TrimPrefix(rule, "!")
		directoryOnly := strings.HasSuffix(pattern, "/")
		pattern = strings.TrimSuffix(pattern, "/")
		anchored := strings.HasPrefix(pattern, "/")
		pattern = strings.TrimPrefix(pattern, "/")
		candidate := relative
		if !strings.Contains(pattern, "/") && !anchored {
			candidate = filepath.Base(fullPath)
			candidate = filepath.ToSlash(candidate)
		}
		matched, err := path.Match(pattern, candidate)
		if err != nil {
			return false, fmt.Errorf("match .gitignore pattern %q: %w", rule, err)
		}
		if matched && (!directoryOnly || isDir) {
			ignored = !negated
		}
	}
	return ignored, nil
}

func sortTree(node *Node) {
	if node == nil {
		return
	}

	sort.Slice(node.Children, func(i, j int) bool {
		a := node.Children[i]
		b := node.Children[j]

		if a.IsDir != b.IsDir {
			return a.IsDir
		}

		aName := strings.ToLower(a.Name)
		bName := strings.ToLower(b.Name)

		if aName != bName {
			return aName < bName
		}

		return a.Name < b.Name
	})

	for _, child := range node.Children {
		sortTree(child)
	}
}

func BuildTree(opts TreeOptions) (*Tree, error) {
	if opts.Depth < -1 {
		return nil, fmt.Errorf("Depth must be -1 or greater, got %d", opts.Depth)
	}

	if err := validateExcludePatterns(opts.Excludes); err != nil {
		return nil, err
	}

	absRoot, err := filepath.Abs(opts.Root) // Converts a relative file path into an absolute path, a path starting from the root directory
	if err != nil {
		return nil, fmt.Errorf("Failed to root path: %w", err)
	}
	var gitIgnorePatterns []string
	if opts.GitIgnore {
		info, err := os.Stat(absRoot)
		if err != nil {
			return nil, fmt.Errorf("access tree root %q: %w", absRoot, err)
		}
		if info.IsDir() {
			gitIgnorePatterns, err = readGitIgnore(absRoot)
			if err != nil {
				return nil, err
			}
		}
	}

	nodes := make(map[string]*Node)

	err = filepath.WalkDir(absRoot, func(path string, entry stdfs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if !os.IsPermission(walkErr) { // Checks wether it is os permission error or not, if not then other error has occurred
				return fmt.Errorf("Walk %q: %w", path, walkErr)
			}

			// If os permission related error has occurred
			return recordWalkError(path, absRoot, walkErr, nodes)
		}

		if path == absRoot && !entry.IsDir() {
			return fmt.Errorf("Root path %q is not a directory", absRoot)
		}

		depth, err := directoryDepth(absRoot, path)
		if err != nil {
			return err
		}

		if opts.Depth != -1 && depth > opts.Depth {
			if entry.IsDir() {
				return stdfs.SkipDir
			}

			return nil
		}

		if path != absRoot {
			excluded, err := isExcluded(entry.Name(), opts.Excludes)
			if err != nil {
				return err
			}

			if excluded {
				if entry.IsDir() {
					return stdfs.SkipDir
				}

				return nil
			}
			ignored, err := isGitIgnored(absRoot, path, entry.IsDir(), gitIgnorePatterns)
			if err != nil {
				return err
			}
			if ignored {
				if entry.IsDir() {
					return stdfs.SkipDir
				}
				return nil
			}
		}

		// If hidden is not included, then check if the file/ dir is hidden or not
		if !opts.IncludeHidden && path != absRoot {
			hidden, err := isHidden(path)

			if err != nil {
				return fmt.Errorf("Check hidden entry %q: %w", path, err)
			}

			// If hidden dir/ file is found, skip the traversal
			if hidden {
				if entry.IsDir() {
					return stdfs.SkipDir
				}

				return nil
			}
		}

		// If dirsOnly is enabled, then skip the traversal of files
		if opts.DirsOnly && !entry.IsDir() {
			return nil
		}

		// Check if the file/ dir is a symlink
		isSymlink := entry.Type()&stdfs.ModeSymlink != 0

		node := &Node{
			Name:      entry.Name(),
			Path:      path,
			IsDir:     entry.IsDir(),
			IsSymlink: isSymlink,
		}

		// If showSize is enabled, then get the size of the file
		if opts.ShowSize && !node.IsDir {
			info, err := entry.Info()
			if err != nil {
				node.SizeError = err.Error()
			} else {
				node.Size = info.Size()
				node.HasSize = true
			}
		}

		nodes[path] = node

		if path != absRoot {
			parentPath := filepath.Dir(path)

			parent, ok := nodes[parentPath]
			if !ok {
				return fmt.Errorf("Parent node not found for %q", path)
			}
			parent.Children = append(parent.Children, node)
		}

		if entry.IsDir() && opts.Depth != -1 && depth == opts.Depth {
			return stdfs.SkipDir
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("Build directory tree: %w", err)
	}

	root, ok := nodes[absRoot]
	if !ok {
		return nil, fmt.Errorf("Root node not found for %q", absRoot)
	}

	sortTree(root)

	return &Tree{
		Root: root,
	}, nil
}

func walkNode(node *Node, fn func(*Node) error) error {
	if node == nil {
		return nil
	}

	if err := fn(node); err != nil {
		return err
	}

	for _, child := range node.Children {
		if err := walkNode(child, fn); err != nil {
			return err
		}

	}

	return nil
}

func (t *Tree) Walk(fn func(*Node) error) error {
	if t == nil || t.Root == nil {
		return nil
	}

	return walkNode(t.Root, fn)
}
