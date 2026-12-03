package fs

import (
	"fmt"
	stdfs "io/fs"
	"os"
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
}

func directoryDepth(root, path string) (int, error) {
	relativePath, err := filepath.Rel(root, path)
	if err != nil {
		return 0, fmt.Errorf("failed to get relative path: %w", err)
	}

	if relativePath == "." {
		return 0, nil
	}

	return len(strings.Split(relativePath, string(filepath.Separator))), nil
}

func BuildTree(opts TreeOptions) (*Tree, error) {
	if opts.Depth < -1 {
		return nil, fmt.Errorf("depth must be -1 or greater, got %d", opts.Depth)
	}

	if err := validateExcludePatterns(opts.Excludes); err != nil {
		return nil, err
	}

	absRoot, err := filepath.Abs(opts.Root)
	if err != nil {
		return nil, fmt.Errorf("failed to root path: %w", err)
	}

	nodes := make(map[string]*Node)

	err = filepath.WalkDir(absRoot, func(path string, entry stdfs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if !os.IsPermission(walkErr) {
				return fmt.Errorf("walk %q: %w", path, walkErr)
			}

			return recordWalkError(path, absRoot, walkErr, nodes)
		}

		if path == absRoot && !entry.IsDir() {
			return fmt.Errorf("root path %q is not a directory", absRoot)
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
		}

		if !opts.IncludeHidden && path != absRoot {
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

		if opts.DirsOnly && !entry.IsDir() {
			return nil
		}

		isSymlink := entry.Type()&stdfs.ModeSymlink != 0

		node := &Node{
			Name:      entry.Name(),
			Path:      path,
			IsDir:     entry.IsDir(),
			IsSymlink: isSymlink,
		}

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
				return fmt.Errorf("parent node not found for %q", path)
			}
			parent.Children = append(parent.Children, node)
		}

		if entry.IsDir() && opts.Depth != -1 && depth == opts.Depth {
			return stdfs.SkipDir
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("build directory tree: %w", err)
	}

	root, ok := nodes[absRoot]
	if !ok {
		return nil, fmt.Errorf("root node not found for %q", absRoot)
	}

	sortTree(root)

	return &Tree{
		Root: root,
	}, nil
}

func (t *Tree) Walk(fn func(*Node) error) error {
	if t == nil || t.Root == nil {
		return nil
	}
	return walkNode(t.Root, fn)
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

func validateExcludePatterns(patterns []string) error {
	for _, pattern := range patterns {
		if pattern == "" {
			return fmt.Errorf("exclude pattern cannot be empty")
		}

		if _, err := filepath.Match(pattern, ""); err != nil {
			return fmt.Errorf(
				"invalid exclude pattern %q: %w",
				pattern,
				err,
			)
		}
	}

	return nil
}

func isExcluded(name string, patterns []string) (bool, error) {
	for _, pattern := range patterns {
		matched, err := filepath.Match(pattern, name)
		if err != nil {
			return false, fmt.Errorf("match exclude pattern %q against %q: %w", pattern, name, err)
		}

		if matched {
			return true, nil
		}
	}
	return false, nil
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

func recordWalkError(path, root string, walkErr error, nodes map[string]*Node) error {
	if path == root {
		return fmt.Errorf("cannot access root directory %q: %w", root, walkErr)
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
	parentPath := filepath.Dir(path)
	parent, ok := nodes[parentPath]
	if !ok {
		return fmt.Errorf("cannot attach inaccessible entry %q: parent %q not found: %w", path, parentPath, walkErr)
	}

	parent.Children = append(parent.Children, node)
	nodes[path] = node

	return nil
}
