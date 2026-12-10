package tui

import "github.com/charmbracelet/lipgloss"

var (
	titleStyle        = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38E8F7")).MarginBottom(1)
	subtitleStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("245")).MarginBottom(1)
	selectedItemStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42")).PaddingLeft(2)
	normalItemStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("252")).PaddingLeft(3)
	helpStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("241")).MarginTop(2)
	statusStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true).MarginTop(1)
)
