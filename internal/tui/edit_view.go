package tui

import (
	"strings"
)

func (m model) viewEditFilePath() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Edit File"))
	b.WriteString("\n\n")
	b.WriteString("Enter the file path relative to the project root:\n\n")
	b.WriteString(m.editFilePathInput.View())
	b.WriteString("\n\n")
	b.WriteString(helpStyle.Render("Enter: Load file • Esc: Back"))

	if m.status != "" {
		b.WriteString("\n\n")
		b.WriteString(statusStyle.Render(m.status))
	}

	return b.String()
}

func (m model) viewEditFile() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("File Editor"))
	b.WriteString("\n")
	b.WriteString(subtitleStyle.Render("File: " + m.editFilePath))
	if m.editModified {
		b.WriteString(statusStyle.Render(" [Modified]"))
	}
	b.WriteString("\n\n")

	b.WriteString(m.editFileContent.View())

	b.WriteString("\n")
	b.WriteString(helpStyle.Render(
		"Ctrl+S: Save • Ctrl+Q/Esc: Exit",
	))

	if m.status != "" {
		b.WriteString("\n\n")
		b.WriteString(statusStyle.Render(m.status))
	}

	return b.String()
}

func (m model) viewEditorExitPrompt() string {
	var builder strings.Builder
	builder.WriteString(titleStyle.Render("Unsaved Changes"))
	builder.WriteString("\n\n")
	builder.WriteString("Save changes before leaving?\n\n")
	options := []string{"Save", "Discard", "Cancel"}
	for i, option := range options {
		if i == m.editorExitSelected {
			builder.WriteString(selectedItemStyle.Render("> " + option))
		} else {
			builder.WriteString(normalItemStyle.Render("  " + option))
		}
		builder.WriteByte('\n')
	}
	builder.WriteString(helpStyle.Render("↑/↓: Select • Enter: Choose • Esc: Cancel"))
	return builder.String()
}
