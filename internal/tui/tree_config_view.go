package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func depthLabel(depth int) string {
	if depth == -1 {
		return "Unlimited"
	}

	return fmt.Sprintf("%d", depth)
}

func onOff(enabled bool) string {
	if enabled {
		return "ON"
	}

	return "OFF"
}

func (m model) viewTreeConfig() string {
	var builder strings.Builder

	builder.WriteString(titleStyle.Render("ctree - Tree Configuration"))
	builder.WriteString("\n")
	builder.WriteString(subtitleStyle.Render("Path: " + m.rootPath))
	builder.WriteString("\n\n")

	excludePattern := "(none)"
	if len(m.config.excludes) > 0 {
		excludePattern = strings.Join(m.config.excludes, ", ")
	}

	options := []string{
		fmt.Sprintf("Depth: %s", depthLabel(m.config.depth)),
		fmt.Sprintf("Include hidden files: %s", onOff(m.config.includeHidden)),
		fmt.Sprintf("Directories only: %s", onOff(m.config.dirsOnly)),
		fmt.Sprintf("Show file sizes: %s", onOff(m.config.showSize)),
		fmt.Sprintf("Export tree: %s", onOff(m.config.export)),
		fmt.Sprintf("Respect .gitignore: %s", onOff(m.config.gitIgnore)),
		"Exclude patterns:",
		"Export filename: " + m.config.output,
		"Generate Tree",
	}

	for i, option := range options {
		if i == m.configSelected {
			builder.WriteString(selectedItemStyle.Render("> " + option))
		} else {
			builder.WriteString(normalItemStyle.Render("  " + option))
		}

		if i == 6 {
			example := excludePattern

			if len(m.config.excludes) == 0 {
				example = "e.g. node_modules, .git, vendor, .venv"
				builder.WriteString(
					lipgloss.NewStyle().
						Foreground(lipgloss.Color("241")).MarginLeft(1).Render(example),
				)
			} else {
				if i == m.configSelected {
					builder.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("42")).MarginLeft(1).Render(example))
				} else {
					builder.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("252")).MarginLeft(1).Render(example))
				}
			}

		}
		builder.WriteString("\n")
	}

	if m.editing == "excludes" {
		builder.WriteString("\n")
		builder.WriteString(subtitleStyle.Render(
			"Enter comma-separated exclude patterns:",
		))
		builder.WriteString("\n")
		builder.WriteString(m.excludeInput.View())
		builder.WriteString("\n")
		builder.WriteString(helpStyle.Render(
			"Enter: Save • Esc: Cancel",
		))
	}

	if m.editing == "filename" {
		builder.WriteString("\n")
		builder.WriteString(subtitleStyle.Render(
			"Enter export filename:",
		))
		builder.WriteString("\n")
		builder.WriteString(m.filenameInput.View())
		builder.WriteString("\n")
		builder.WriteString(helpStyle.Render(
			"Enter: Save • Esc: Cancel",
		))
	}

	if m.editing == "" {
		builder.WriteString("\n")
		builder.WriteString(helpStyle.Render(
			"↑/K: Navigate • Enter: Select/Edit • Esc: Back",
		))
	}

	if m.status != "" {
		builder.WriteString("\n\n")
		builder.WriteString(statusStyle.Render(m.status))
	}

	return builder.String()
}
