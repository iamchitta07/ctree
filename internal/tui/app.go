package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	message string
}

func initalModel() model {
	return model{
		message: "Welcome to ctree!",
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		default:
			m.message = fmt.Sprintf("You pressed: %s", msg.String())
		}
	}
	return m, nil
}

func (m model) View() string {
	return fmt.Sprintf("%s\n\nPress any key to see its name. \nPress q or Ctrl+C to quit.\n", m.message)
}

func Run() error {
	program := tea.NewProgram(initalModel())

	_, err := program.Run()
	if err != nil {
		return fmt.Errorf("run terminal application: %w", err)
	}

	return nil
}
