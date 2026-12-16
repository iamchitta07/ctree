package fs

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

type FindOptions struct {
	Root          string
	Pattern       string
	IncludeHidden bool
	Excludes      []string
	Depth         int
	DepthSet      bool
	Type          string
	Regex         bool
	IgnoreCase    bool
	IgnoreCaseSet bool
}

type FindResult struct {
	Name      string
	Path      string
	IsDir     bool
	IsSymlink bool
}

func Find(opts FindOptions) ([]FindResult, error) {
	if opts.DepthSet && opts.Depth < -1 {
		return nil, fmt.Errorf("search depth must be -1 or greater, got %d", opts.Depth)
	}
	depth := opts.Depth
	if !opts.DepthSet {
		depth = -1
	}
	tree, err := BuildTree(TreeOptions{
		Root:          opts.Root,
		Depth:         depth,
		IncludeHidden: opts.IncludeHidden,
		Excludes:      opts.Excludes,
	})
	if err != nil {
		return nil, fmt.Errorf("build search tree: %w", err)
	}
	return FindInTreeOptions(tree, opts)
}

func FindInTree(tree *Tree, pattern string) ([]FindResult, error) {
	return FindInTreeOptions(tree, FindOptions{Pattern: pattern})
}

func FindInTreeOptions(tree *Tree, opts FindOptions) ([]FindResult, error) {
	if tree == nil || tree.Root == nil {
		return nil, fmt.Errorf("tree is nil or has no root")
	}

	if opts.Pattern == "" {
		return nil, fmt.Errorf("search pattern cannot be empty")
	}

	if opts.Type == "" {
		opts.Type = "all"
	}
	if opts.Type != "all" && opts.Type != "file" && opts.Type != "dir" {
		return nil, fmt.Errorf("invalid search type %q: want all, file, or dir", opts.Type)
	}
	ignoreCase := true
	if opts.IgnoreCaseSet {
		ignoreCase = opts.IgnoreCase
	}
	matcher, err := newNameMatcher(opts.Pattern, opts.Regex, ignoreCase)
	if err != nil {
		return nil, err
	}

	var results []FindResult

	err = tree.Walk(func(node *Node) error {
		if node == nil || node == tree.Root {
			return nil
		}
		if opts.Type == "file" && node.IsDir || opts.Type == "dir" && !node.IsDir {
			return nil
		}
		if matcher(node.Name) {
			results = append(results, FindResult{
				Name:      node.Name,
				Path:      node.Path,
				IsDir:     node.IsDir,
				IsSymlink: node.IsSymlink,
			})
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("searching tree: %w", err)
	}
	return results, nil
}

func newNameMatcher(query string, useRegex, ignoreCase bool) (func(string) bool, error) {
	if useRegex {
		if ignoreCase {
			query = "(?i)" + query
		}
		re, err := regexp.Compile(query)
		if err != nil {
			return nil, fmt.Errorf("invalid search regular expression: %w", err)
		}
		return re.MatchString, nil
	}

	if ignoreCase {
		query = strings.ToLower(query)
	}
	if strings.ContainsAny(query, "*?[") {
		if _, err := filepath.Match(query, ""); err != nil {
			return nil, fmt.Errorf("invalid search pattern %q: %w", query, err)
		}
		return func(name string) bool {
			if ignoreCase {
				name = strings.ToLower(name)
			}
			matched, _ := filepath.Match(query, name)
			return matched
		}, nil
	}
	return func(name string) bool {
		if ignoreCase {
			name = strings.ToLower(name)
		}
		return strings.Contains(name, query)
	}, nil
}
