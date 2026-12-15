package tui

import (
	"strings"
)

func (m model) viewFilePathFunc() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("View File"))
	b.WriteString("\n\n")
	b.WriteString("Enter the file path relative to the project root:\n\n")
	b.WriteString(m.viewFilePathInput.View())
	b.WriteString("\n\n")

	if m.loadingViewFile {
		b.WriteString(statusStyle.Render("Loading file..."))
	} else {
		b.WriteString(helpStyle.Render("Enter: Load file • Esc: Back"))
	}

	if m.status != "" {
		b.WriteString("\n\n")
		b.WriteString(statusStyle.Render(m.status))
	}

	return b.String()
}

func (m model) viewFile() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("File Viewer"))
	b.WriteString("\n")
	b.WriteString(subtitleStyle.Render("File: " + m.viewFilePath))
	b.WriteString("\n\n")

	b.WriteString(m.viewFileViewport.View())

	b.WriteString("\n")
	b.WriteString(helpStyle.Render(
		"↑/↓: Scroll • PgUp/PgDn: Page • Home/End: Top/Bottom • Esc: Back",
	))

	if m.status != "" {
		b.WriteString("\n\n")
		b.WriteString(statusStyle.Render(m.status))
	}

	return b.String()
}
