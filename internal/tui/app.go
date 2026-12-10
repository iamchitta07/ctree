package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/iamchitta07/ctree/internal/fs"
)

type model struct {
	options  []string
	selected int
	status   string
	rootPath string

	config         treeConfig
	configView     bool
	configSelected int
	excludeInput   textinput.Model
	filenameInput  textinput.Model
	editing        string

	treeOutputView bool
	treeOutput     string
	treeViewport   viewport.Model
	generating     bool

	findView     bool
	findInput    textinput.Model
	findResults  []fs.FindResult
	findViewport viewport.Model
	searching    bool
}

func initialModel(rootPath string) model {
	excludeInput := textinput.New()
	excludeInput.Placeholder = "node_modules, .git, vendor"
	excludeInput.CharLimit = 256
	excludeInput.Width = 40

	filenameInput := textinput.New()
	filenameInput.Placeholder = "ctree.txt"
	filenameInput.CharLimit = 256
	filenameInput.Width = 40
	filenameInput.SetValue("ctree.txt")

	findInput := textinput.New()
	findInput.Placeholder = "Enter search pattern..."
	findInput.CharLimit = 256
	findInput.Width = 40

	return model{
		options: []string{
			"Browse Tree",
			"Find",
			"Exit",
		},
		selected:      0,
		rootPath:      rootPath,
		config:        initialTreeConfig(),
		excludeInput:  excludeInput,
		filenameInput: filenameInput,
		treeViewport:  viewport.New(80, 20),
		findInput:     findInput,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case treeGeneratedMsg:
		m.generating = false

		if msg.err != nil {
			m.status = msg.err.Error()
			return m, nil
		}

		m.treeOutput = msg.output
		m.treeViewport.SetContent(msg.output)
		m.treeViewport.GotoTop()
		m.treeOutputView = true

		if msg.exportErr != nil {
			m.status = msg.exportErr.Error()
		} else if msg.exportPath != "" {
			m.status = fmt.Sprintf("Tree exported successfully: %s", msg.exportPath)
		} else {
			m.status = ""
		}

		return m, nil
	case tea.WindowSizeMsg:
		width := msg.Width - 2
		height := msg.Height - 3

		if width < 1 {
			width = 1
		}

		if height < 1 {
			height = 1
		}

		m.treeViewport.Width = width
		m.treeViewport.Height = height

		return m, nil

	case tea.KeyMsg:
		if m.treeOutputView {
			switch msg.String() {
			case "ctrl+c":
				return m, tea.Quit

			case "esc", "q":
				m.treeOutputView = false
				return m, nil
			}

			var cmd tea.Cmd
			m.treeViewport, cmd = m.treeViewport.Update(msg)
			return m, cmd
		}

		if m.editing != "" {
			switch msg.String() {
			case "enter":
				if m.editing == "excludes" {
					var patterns []string

					for _, pattern := range strings.Split(m.excludeInput.Value(), ",") {
						pattern = strings.TrimSpace(pattern)

						if pattern != "" {
							patterns = append(patterns, pattern)
						}
					}

					m.config.excludes = patterns
				}

				if m.editing == "filename" {
					filename := strings.TrimSpace(m.filenameInput.Value())

					if filename == "" {
						filename = "ctree.txt"
					}

					m.config.output = filename
					m.filenameInput.SetValue(filename)
				}

				m.editing = ""
				m.excludeInput.Blur()
				m.filenameInput.Blur()

				return m, nil

			case "esc":
				m.editing = ""
				m.excludeInput.Blur()
				m.filenameInput.Blur()

				return m, nil

			default:
				var cmd tea.Cmd

				if m.editing == "excludes" {
					m.excludeInput, cmd = m.excludeInput.Update(msg)
				} else if m.editing == "filename" {
					m.filenameInput, cmd = m.filenameInput.Update(msg)
				}

				return m, cmd
			}
		}

		if m.configView {
			if m.generating {
				if msg.String() == "ctrl+c" {
					return m, tea.Quit
				}
				return m, nil
			}
			switch msg.String() {
			case "ctrl+c":
				return m, tea.Quit

			case "esc", "q":
				m.configView = false
				m.configSelected = 0
				m.status = ""
				return m, nil

			case "up", "k":
				if m.configSelected > 0 {
					m.configSelected--
				}

			case "down", "j":
				if m.configSelected < 7 {
					m.configSelected++
				}

			case "left", "h", "right", "l", "enter":
				switch m.configSelected {
				case 0:
					switch msg.String() {
					case "left", "h":
						if m.config.depth == -1 || m.config.depth == 1 {
							m.config.depth = -1
						} else {
							m.config.depth -= 1
						}
					case "right", "l", "enter":
						if m.config.depth == -1 || m.config.depth == 0 {
							m.config.depth = 1
						} else {
							m.config.depth += 1
						}
					}

				case 1:
					m.config.includeHidden = !m.config.includeHidden

				case 2:
					m.config.dirsOnly = !m.config.dirsOnly

				case 3:
					m.config.showSize = !m.config.showSize

				case 4:
					m.config.export = !m.config.export

				case 5:
					if msg.String() == "enter" {
						m.editing = "excludes"
						m.excludeInput.SetValue(strings.Join(m.config.excludes, ", "))
						return m, m.excludeInput.Focus()
					}

				case 6:
					if msg.String() == "enter" {
						m.editing = "filename"
						m.filenameInput.SetValue(m.config.output)
						return m, m.filenameInput.Focus()
					}

				case 7:
					if msg.String() == "enter" {
						if m.generating {
							return m, nil
						}

						m.generating = true
						m.status = "Generating directory tree..."

						return m, generateTree(m.rootPath, m.config)
					}
				}
			}

			return m, nil
		}

		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.selected > 0 {
				m.selected--
			}

		case "down", "j":
			if m.selected < len(m.options)-1 {
				m.selected++
			}

		case "enter":
			if len(m.options) == 0 {
				return m, nil
			}

			switch m.options[m.selected] {
			case "Browse Tree":
				m.configView = true
				m.configSelected = 0
				m.config = initialTreeConfig()
				m.status = ""

			case "Find":
				m.status = "Find is coming soon."

			case "Exit":
				return m, tea.Quit
			}
		}
	}

	return m, nil
}

func (m model) View() string {
	if m.treeOutputView {
		return m.viewTree()
	}

	if m.configView {
		return m.viewTreeConfig()
	}

	var builder strings.Builder

	builder.WriteString(titleStyle.Render("ctree"))
	builder.WriteString("\n")
	builder.WriteString(subtitleStyle.Render("Interactive Filesystem Manager"))
	builder.WriteString("\n")

	for i, option := range m.options {
		if i == m.selected {
			builder.WriteString(selectedItemStyle.Render("> " + option))
		} else {
			builder.WriteString(normalItemStyle.Render("  " + option))
		}
		builder.WriteString("\n")
	}

	builder.WriteString(helpStyle.Render(
		"↑/K: Up • ↓/J: Down • Enter: Select • Q: Quit",
	))

	if m.status != "" {
		builder.WriteString("\n\n")
		builder.WriteString(statusStyle.Render(m.status))
	}

	return builder.String()
}

func Run(rootPath string) error {
	program := tea.NewProgram(initialModel(rootPath))

	_, err := program.Run()
	if err != nil {
		return fmt.Errorf("Run terminal application: %w", err)
	}

	return nil
}
