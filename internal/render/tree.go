package render

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/iamchitta07/ctree/internal/fs"
)

func renderNode(builder *strings.Builder, node *fs.Node, prefix string, isLast bool) {
	branch := "├── "
	if isLast {
		branch = "└── "
	}

	eleName := node.Name
	if node.IsDir {
		eleName += "/"
	}

	builder.WriteString(prefix)
	builder.WriteString(branch)
	builder.WriteString(eleName)

	if node.HasSize {
		builder.WriteString(" (")
		builder.WriteString(strconv.FormatInt(node.Size, 10))
		builder.WriteString(" B)")
	}

	if node.Error != "" {
		builder.WriteString(" [error: ")
		builder.WriteString(node.Error)
		builder.WriteByte(']')
	}

	builder.WriteByte('\n')

	childPrefix := prefix

	if isLast {
		childPrefix += "    "
	} else {
		childPrefix += "│   "
	}

	for i, child := range node.Children {
		childIsLast := i == len(node.Children)-1
		renderNode(builder, child, childPrefix, childIsLast)
	}
}

func Render(tree *fs.Tree) string {
	if tree == nil || tree.Root == nil {
		return ""
	}

	var builder strings.Builder

	eleName := tree.Root.Name
	if tree.Root.IsDir {
		eleName += "/"
	}
	builder.WriteString(eleName)
	builder.WriteByte('\n')

	for i, node := range tree.Root.Children {
		isLast := i == len(tree.Root.Children)-1
		renderNode(&builder, node, "", isLast)
	}
	return builder.String()
}

// Section for Find, highlighted tree
func BuildHighlightSet(tree *fs.Tree, matches []fs.FindResult) map[string]struct{} {
	highlighted := make(map[string]struct{})

	if tree == nil || tree.Root == nil {
		return highlighted
	}

	matchPaths := make(map[string]struct{}, len(matches))

	for _, match := range matches {
		matchPaths[filepath.Clean(match.Path)] = struct{}{}
	}

	var backtrack func(node *fs.Node) bool

	backtrack = func(node *fs.Node) bool {
		if node == nil {
			return false
		}

		currentPath := filepath.Clean(node.Path)

		_, containsMatch := matchPaths[currentPath]

		for _, child := range node.Children {
			if backtrack(child) {
				containsMatch = true
			}
		}

		if containsMatch {
			highlighted[currentPath] = struct{}{}
		}

		return containsMatch
	}

	backtrack(tree.Root)

	return highlighted
}

func RenderWithHighlights(tree *fs.Tree, highlighted map[string]struct{}, noColor bool) string {
	if tree == nil || tree.Root == nil {
		return ""
	}

	var builder strings.Builder

	highlightStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)

	rootPath := filepath.Clean(tree.Root.Path)

	rootName := tree.Root.Name
	if !noColor {
		if _, ok := highlighted[rootPath]; ok {
			rootName = highlightStyle.Render(rootName)
		}

	}
	builder.WriteString(rootName)
	builder.WriteString("\n")

	for i, node := range tree.Root.Children {
		isLast := i == len(tree.Root.Children)-1
		renderHighlightedNode(&builder, node, "", isLast, highlighted, highlightStyle, noColor)
	}
	return builder.String()
}

func renderHighlightedNode(
	builder *strings.Builder,
	node *fs.Node,
	prefix string,
	isLast bool,
	highlighted map[string]struct{},
	style lipgloss.Style,
	noColor bool,
) {
	nodePath := filepath.Clean(node.Path)
	_, isHighlighted := highlighted[nodePath]

	branch := "├── "
	if isLast {
		branch = "└── "
	}

	// The complete connector belongs to the current node's path.
	connector := prefix + branch

	if isHighlighted && !noColor {
		builder.WriteString(style.Render(connector))
		builder.WriteString(style.Render(node.Name))
	} else {
		builder.WriteString(connector)
		builder.WriteString(node.Name)
	}

	if node.HasSize {
		builder.WriteString(" (")
		builder.WriteString(strconv.FormatInt(node.Size, 10))
		builder.WriteString(" B)")
	}

	if node.Error != "" {
		builder.WriteString(" [error: ")
		builder.WriteString(node.Error)
		builder.WriteByte(']')
	}

	builder.WriteByte('\n')

	childPrefix := prefix

	if isLast {
		childPrefix += "    "
	} else {
		childPrefix += "│   "
	}

	for i, child := range node.Children {
		childIsLast := i == len(node.Children)-1

		renderHighlightedNode(
			builder,
			child,
			childPrefix,
			childIsLast,
			highlighted,
			style,
			noColor,
		)
	}
}
