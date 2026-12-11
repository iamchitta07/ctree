package tui

import (
	"strings"
)

func (m model) viewDeleteFile() string {
	var builder strings.Builder

	builder.WriteString(titleStyle.Render("ctree - Delete Files"))
	builder.WriteString("\n")

	builder.WriteString(subtitleStyle.Render("Delete files inside the selected project directory"))
	builder.WriteString("\n\n")

	builder.WriteString(m.deleteFileInput.View())
	builder.WriteString("\n\n")

	if m.deletingFile {
		builder.WriteString(statusStyle.Render("Deleting files..."))
	} else {
		builder.WriteString(helpStyle.Render("Enter: Delete Files • Esc/Q: Back"))
	}

	if m.status != "" && !m.deletingFile {
		builder.WriteString("\n")
		builder.WriteString(statusStyle.Render(m.status))
	}

	return builder.String()
}

func (m model) viewDeleteDir() string {
	var builder strings.Builder

	builder.WriteString(titleStyle.Render("ctree - Delete Directories"))
	builder.WriteString("\n")

	builder.WriteString(subtitleStyle.Render("Delete directories inside the selected project directory"))
	builder.WriteString("\n\n")

	builder.WriteString(m.deleteDirInput.View())
	builder.WriteString("\n\n")

	if m.deletingDir {
		builder.WriteString(statusStyle.Render("Deleting directories..."))
	} else {
		builder.WriteString(helpStyle.Render("Enter: Delete Directories • Esc/Q: Back"))
	}

	if m.status != "" && !m.deletingDir {
		builder.WriteString("\n")
		builder.WriteString(statusStyle.Render(m.status))
	}

	return builder.String()
}
