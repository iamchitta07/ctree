package tui

import (
	"fmt"
	"strings"
)

func (m model) viewRename() string {
	var b strings.Builder

	title := "Rename File"
	if m.renameKind == "directory" {
		title = "Rename Directory"
	}

	b.WriteString(titleStyle.Render(title))
	b.WriteString("\n\n")

	if m.renameStep == 0 {
		b.WriteString("Enter the source path relative to the project root:\n\n")
		b.WriteString(m.renameSourceInput.View())
	} else {
		b.WriteString("Source: " + m.renameSourceInput.Value())
		b.WriteString("\n\n")
		b.WriteString("Enter the new name:\n\n")
		b.WriteString(m.renameNewNameInput.View())
	}

	b.WriteString("\n\n")
	b.WriteString(helpStyle.Render("Enter: Continue • Esc: Back"))

	if m.status != "" {
		b.WriteString("\n\n")
		b.WriteString(statusStyle.Render(m.status))
	}

	return fmt.Sprintf("%s", b.String())
}
