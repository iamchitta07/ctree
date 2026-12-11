package tui

import (
	"strings"
)

func (m model) viewCreateFile() string {
	var builder strings.Builder

	builder.WriteString(titleStyle.Render("ctree - Create Files"))
	builder.WriteString("\n")

	builder.WriteString(subtitleStyle.Render("Create new files inside the selected project directory"))
	builder.WriteString("\n\n")

	builder.WriteString(m.createFileInput.View())
	builder.WriteString("\n\n")

	if m.creatingFile {
		builder.WriteString(statusStyle.Render("Creating files..."))
	} else {
		builder.WriteString(helpStyle.Render("Enter: Create Files • Esc/Q: Back"))
	}

	if m.status != "" && !m.creatingFile {
		builder.WriteString("\n")
		builder.WriteString(statusStyle.Render(m.status))
	}

	return builder.String()
}

func (m model) viewCreateDir() string {
	var builder strings.Builder

	builder.WriteString(titleStyle.Render("ctree - Create Directories"))
	builder.WriteString("\n")

	builder.WriteString(subtitleStyle.Render("Create new directories inside the selected project directory"))
	builder.WriteString("\n\n")

	builder.WriteString(m.createDirInput.View())
	builder.WriteString("\n\n")

	if m.creatingDir {
		builder.WriteString(statusStyle.Render("Creating directories..."))
	} else {
		builder.WriteString(helpStyle.Render("Enter: Create Directories • Esc/Q: Back"))
	}

	if m.status != "" && !m.creatingDir {
		builder.WriteString("\n")
		builder.WriteString(statusStyle.Render(m.status))
	}

	return builder.String()
}
