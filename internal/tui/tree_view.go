package tui

import (
	"strings"
)

func (m model) viewTree() string {
	var builder strings.Builder

	builder.WriteString(titleStyle.Render("ctree - Directory Tree"))
	builder.WriteString("\n")
	builder.WriteString(subtitleStyle.Render(m.rootPath))
	builder.WriteString("\n")

	builder.WriteString(m.treeViewport.View())
	builder.WriteString("\n")

	builder.WriteString(helpStyle.Render(
		"↑/↓: Scroll • PgUp/PgDn: Page • Home/End: Top/Bottom • Esc/Q: Back",
	))

	if m.status != "" {
		builder.WriteString("\n")
		builder.WriteString(statusStyle.Render(m.status))
	}

	return builder.String()
}
