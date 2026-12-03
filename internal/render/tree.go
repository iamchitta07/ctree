package render

import (
	"strconv"
	"strings"

	"github.com/iamchitta07/ctree/internal/fs"
)

func Render(tree *fs.Tree) string {
	if tree == nil || tree.Root == nil {
		return ""
	}

	var builder strings.Builder

	builder.WriteString(tree.Root.Name)
	builder.WriteByte('\n')

	for i, node := range tree.Root.Children {
		isLast := i == len(tree.Root.Children)-1
		renderNode(&builder, node, "", isLast)
	}
	return builder.String()
}

func renderNode(builder *strings.Builder, node *fs.Node, prefix string, isLast bool) {
	branch := "├── "
	if isLast {
		branch = "└── "
	}

	builder.WriteString(prefix)
	builder.WriteString(branch)
	builder.WriteString(node.Name)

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
