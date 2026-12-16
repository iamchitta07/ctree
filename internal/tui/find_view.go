package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/iamchitta07/ctree/internal/fs"
)

type findCompletedMsg struct {
	results []fs.FindResult
	err     error
}

func (m model) viewFind() string {
	var builder strings.Builder

	builder.WriteString(titleStyle.Render("ctree - Find"))
	builder.WriteString("\n")

	builder.WriteString(subtitleStyle.Render(
		"Enter a filename or wildcard pattern",
	))
	builder.WriteString("\n\n")

	builder.WriteString(m.findInput.View())
	builder.WriteString("\n\n")

	if m.searching {
		builder.WriteString(statusStyle.Render("Searching..."))
	} else {
		builder.WriteString(helpStyle.Render("Enter: Search • Esc: Back"))
	}

	if m.status != "" {
		builder.WriteString("\n")
		builder.WriteString(statusStyle.Render(m.status))
	}

	return builder.String()
}

func renderFindResults(results []fs.FindResult) string {
	return renderFindResultsAt(results, -1)
}

func renderFindResultsAt(results []fs.FindResult, selected int) string {
	return renderFindResultsAtRoot(results, selected, "")
}

func renderFindResultsAtRoot(results []fs.FindResult, selected int, root string) string {
	var builder strings.Builder

	if len(results) == 0 {
		return "No matching entries found."
	}

	for i, result := range results {
		entryType := "[FILE]"
		if result.IsDir {
			entryType = "[DIR] "
		}

		if result.IsSymlink {
			entryType = "[LINK]"
		}

		displayPath := result.Path
		if root != "" {
			if relative, err := filepath.Rel(root, result.Path); err == nil {
				displayPath = relative
			}
		}
		line := fmt.Sprintf("%s %s", entryType, displayPath)
		if i == selected {
			builder.WriteString(selectedItemStyle.Render("> " + line))
		} else {
			builder.WriteString(normalItemStyle.Render("  " + line))
		}
		builder.WriteByte('\n')
	}

	return builder.String()
}

func (m model) viewFindResults() string {
	var builder strings.Builder

	builder.WriteString(titleStyle.Render("ctree - Search Results"))
	builder.WriteString("\n")

	builder.WriteString(
		subtitleStyle.Render(
			fmt.Sprintf("Pattern: %s", m.findInput.Value()),
		),
	)
	builder.WriteString("\n\n")

	builder.WriteString(m.findViewport.View())
	builder.WriteString("\n")

	builder.WriteString(
		helpStyle.Render("↑/↓ or J/K: Select • Enter: Actions • PgUp/PgDn: Scroll • Esc: Back"),
	)

	return builder.String()
}

func (m model) selectedFindResult() fs.FindResult {
	return m.findResults[m.findSelected]
}

func findActions(result fs.FindResult) []string {
	actions := make([]string, 0, 4)
	if !result.IsDir && !result.IsSymlink {
		actions = append(actions, "Edit File", "View File")
	}
	actions = append(actions, "Delete Entry")
	if !result.IsSymlink {
		actions = append(actions, "Rename Entry")
	}
	actions = append(actions, "Back", "Exit")
	return actions
}

func (m model) viewFindActions() string {
	result := m.selectedFindResult()
	actions := findActions(result)
	if !m.standaloneFind {
		actions = actions[:len(actions)-1]
	}
	var builder strings.Builder
	builder.WriteString(titleStyle.Render("ctree - Match Actions"))
	builder.WriteString("\n\n")
	displayPath := result.Path
	if relative, err := filepath.Rel(m.rootPath, result.Path); err == nil {
		displayPath = relative
	}
	builder.WriteString(subtitleStyle.Render(displayPath))
	builder.WriteString("\n\n")
	for i, action := range actions {
		if i == m.findActionIndex {
			builder.WriteString(selectedItemStyle.Render("> " + action))
		} else {
			builder.WriteString(normalItemStyle.Render("  " + action))
		}
		builder.WriteByte('\n')
	}
	builder.WriteString(helpStyle.Render("↑/↓ or J/K: Select • Enter: Choose • Esc: Back"))
	return builder.String()
}
