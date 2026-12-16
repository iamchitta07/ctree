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

func (m model) viewConfirmDelete() string {
	var builder strings.Builder

	title := "Confirm File Deletion"
	description := "The following files will be deleted:"

	if m.pendingDeleteType == "directory" {
		title = "Confirm Directory Deletion"
		description = "The following directories and their contents will be deleted:"
	}

	builder.WriteString(titleStyle.Render(title))
	builder.WriteString("\n\n")

	builder.WriteString(subtitleStyle.Render(description))
	builder.WriteString("\n\n")

	names, err := parseBatchPaths(m.pendingDelete)
	if err != nil {
		names = []string{m.pendingDelete}
	}
	for _, name := range names {
		builder.WriteString(normalItemStyle.Render("• " + name))
		builder.WriteString("\n")
	}

	builder.WriteString("\n")

	options := []string{"Cancel", "Confirm"}

	for i, option := range options {
		if i == m.confirmSelected {
			builder.WriteString(selectedItemStyle.Render("> " + option))
		} else {
			builder.WriteString(normalItemStyle.Render("  " + option))
		}

		builder.WriteString("\n")
	}

	builder.WriteString(
		helpStyle.Render("↑/W: Up • ↓/S: Down • Enter: Choose • Esc: Cancel"),
	)

	return builder.String()
}
