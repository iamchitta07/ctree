package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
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

	findView        bool
	findInput       textinput.Model
	findResults     []fs.FindResult
	findViewport    viewport.Model
	searching       bool
	findResultsView bool

	createFileView  bool
	createFileInput textinput.Model
	creatingFile    bool

	createDirView  bool
	createDirInput textinput.Model
	creatingDir    bool

	deleteFileView  bool
	deleteFileInput textinput.Model
	deletingFile    bool

	deleteDirView  bool
	deleteDirInput textinput.Model
	deletingDir    bool

	confirmDelete     bool
	pendingDelete     string
	pendingDeleteType string
	confirmSelected   int

	editFileView      bool
	editFilePath      string
	editFilePathInput textinput.Model
	editFilePathView  bool
	editFileContent   textarea.Model

	loadingFile bool
	savingFile  bool

	renameView bool

	renameSourceInput  textinput.Model
	renameNewNameInput textinput.Model

	renameStep int
	renaming   bool

	renameKind string

	viewFileView      bool
	viewFilePath      string
	viewFilePathInput textinput.Model
	viewFilePathView  bool
	viewFileViewport  viewport.Model
	loadingViewFile   bool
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

	createFIleInput := textinput.New()
	createFIleInput.Placeholder = "Enter file names (White space separated)"
	createFIleInput.CharLimit = 256
	createFIleInput.Width = 80

	deleteFileInput := textinput.New()
	deleteFileInput.Placeholder = "Enter file names (White space separated)"
	deleteFileInput.CharLimit = 256
	deleteFileInput.Width = 80

	createDirInput := textinput.New()
	createDirInput.Placeholder = "Enter directory names (White space separated)"
	createDirInput.CharLimit = 256
	createDirInput.Width = 80

	deleteDirInput := textinput.New()
	deleteDirInput.Placeholder = "Enter directory names (White space separated)"
	deleteDirInput.CharLimit = 256
	deleteDirInput.Width = 80

	editFileInput := textinput.New()
	editFileInput.Placeholder = "ctree.txt"
	editFileInput.CharLimit = 256
	editFileInput.Width = 80

	editFileContent := textarea.New()
	editFileContent.SetWidth(80)
	editFileContent.SetHeight(20)

	renameSourceInput := textinput.New()
	renameSourceInput.Placeholder = "Enter source path..."
	renameSourceInput.CharLimit = 256
	renameSourceInput.Width = 80

	renameNewNameInput := textinput.New()
	renameNewNameInput.Placeholder = "Enter new name..."
	renameNewNameInput.CharLimit = 256
	renameNewNameInput.Width = 80

	viewFilePathInput := textinput.New()
	viewFilePathInput.Placeholder = "Enter file path..."
	viewFilePathInput.CharLimit = 256
	viewFilePathInput.Width = 50

	findViewport := viewport.New(80, 20)
	viewFileViewport := viewport.New(80, 20)

	return model{
		options: []string{
			"Browse Tree",
			"Find",
			"Create File",
			"Create Directory",
			"Delete File",
			"Delete Directory",
			"Edit File",
			"View File",
			"Rename File",
			"Rename Directory",
			"Exit",
		},
		selected:      0,
		rootPath:      rootPath,
		config:        initialTreeConfig(),
		excludeInput:  excludeInput,
		filenameInput: filenameInput,
		treeViewport:  viewport.New(80, 20),

		findInput:    findInput,
		findViewport: findViewport,

		createFileInput: createFIleInput,

		createDirInput: createDirInput,

		deleteFileInput: deleteFileInput,

		deleteDirInput: deleteDirInput,

		editFilePathInput: editFileInput,
		editFileContent:   editFileContent,

		renameNewNameInput: renameNewNameInput,
		renameSourceInput:  renameSourceInput,

		viewFilePathInput: viewFilePathInput,
		viewFileViewport:  viewFileViewport,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case viewedFileLoadedMsg:
		m.loadingViewFile = false

		if msg.err != nil {
			m.status = fmt.Sprintf("Error viewing file: %v", msg.err)
			return m, nil
		}

		m.viewFilePath = msg.path
		m.viewFileViewport.SetContent(msg.content)
		m.viewFileViewport.GotoTop()

		m.status = ""
		m.viewFilePathInput.Blur()

		m.viewFilePathView = false
		m.viewFileView = true

		return m, nil

	case entryRenamedMsg:
		m.renaming = false

		if msg.err != nil {
			m.status = msg.err.Error()
			return m, nil
		}

		m.status = fmt.Sprintf(
			"Renamed successfully: %s -> %s",
			msg.oldPath,
			msg.newName,
		)

		m.renameSourceInput.SetValue("")
		m.renameNewNameInput.SetValue("")

		m.renameView = false
		m.renameStep = 0

		return m, nil

	case fileSavedMsg:
		m.savingFile = false

		if msg.err != nil {
			m.status = msg.err.Error()
			return m, nil
		}

		m.status = fmt.Sprintf("Saved successfully: %s", msg.path)
		return m, nil

	case fileLoadedMsg:
		m.loadingFile = false
		if msg.err != nil {
			m.status = msg.err.Error()
			return m, nil
		}

		m.editFileContent.SetValue(msg.content)
		m.editFilePath = msg.path
		m.editFileView = true

		return m, m.editFileContent.Focus()

	case dirDeletedMsg:
		m.deletingDir = false
		if msg.err != nil {
			m.status = msg.err.Error()
			return m, nil
		}

		m.status = fmt.Sprintf("Deleted directories: %s", msg.path)
		m.deleteDirInput.SetValue("")

		return m, nil

	case fileDeletedMsg:
		m.deletingFile = false
		if msg.err != nil {
			m.status = msg.err.Error()
			return m, nil
		}

		m.status = fmt.Sprintf("Deleted files: %s", msg.path)
		m.deleteFileInput.SetValue("")

		return m, nil

	case dirCreatedMsg:
		m.creatingDir = false
		if msg.err != nil {
			m.status = msg.err.Error()
			return m, nil
		}

		m.status = fmt.Sprintf("Created directories: %s", msg.path)
		m.createDirInput.SetValue("")

		return m, nil

	case fileCreatedMsg:
		m.creatingFile = false
		if msg.err != nil {
			m.status = msg.err.Error()
			return m, nil
		}

		m.status = fmt.Sprintf("Created files: %s", msg.path)
		m.createFileInput.SetValue("")

		return m, nil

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
		m.viewFileViewport.Width = width
		m.viewFileViewport.Height = height

		editorWidth := msg.Width - 4
		editorHeight := msg.Height - 9

		if editorWidth < 1 {
			editorWidth = 1
		}

		if editorHeight < 1 {
			editorHeight = 1
		}

		m.editFileContent.SetWidth(editorWidth)
		m.editFileContent.SetHeight(editorHeight)

		return m, nil

	case findCompletedMsg:
		m.searching = false

		if msg.err != nil {
			m.status = msg.err.Error()
			m.findResults = nil
			m.findResultsView = false
			return m, nil
		}

		m.findResults = msg.results

		if len(msg.results) == 0 {
			m.status = "No matching files or directories found."
			m.findResultsView = false
			return m, nil
		}

		m.status = fmt.Sprintf("Found %d matching entries.", len(msg.results))

		m.findViewport.SetContent(renderFindResults(m.findResults))
		m.findViewport.GotoTop()
		m.findResultsView = true

		return m, nil

	case tea.KeyMsg:
		if m.viewFilePathView {
			if m.loadingViewFile {
				return m, nil
			}
			switch msg.String() {
			case "esc":
				m.viewFilePathView = false
				m.viewFilePathInput.Reset()
				m.viewFilePathInput.Blur()
				m.status = ""
				return m, nil

			case "enter":
				path := strings.TrimSpace(m.viewFilePathInput.Value())

				if path == "" {
					m.status = "Please enter a file path."
					return m, nil
				}

				m.loadingViewFile = true
				m.status = "Loading file..."

				return m, loadViewedFile(m.rootPath, path)
			}

			var cmd tea.Cmd
			m.viewFilePathInput, cmd = m.viewFilePathInput.Update(msg)
			return m, cmd
		}

		if m.renameView {
			if m.renaming {
				return m, nil
			}

			switch msg.String() {
			case "esc", "q":
				m.renameView = false
				m.renameStep = 0
				m.renameSourceInput.Blur()
				m.renameNewNameInput.Blur()
				m.status = ""
				return m, nil

			case "enter":
				if m.renameStep == 0 {
					source := strings.TrimSpace(m.renameSourceInput.Value())

					if source == "" {
						m.status = "Please enter a source path."
						return m, nil
					}

					m.renameStep = 1
					m.status = ""
					return m, m.renameNewNameInput.Focus()
				}

				newName := strings.TrimSpace(m.renameNewNameInput.Value())

				if newName == "" {
					m.status = "Please enter a new name."
					return m, nil
				}

				m.renaming = true
				m.status = "Renaming entry..."

				return m, renameEntry(
					m.rootPath,
					m.renameSourceInput.Value(),
					newName,
				)
			}

			var cmd tea.Cmd

			if m.renameStep == 0 {
				m.renameSourceInput, cmd = m.renameSourceInput.Update(msg)
			} else {
				m.renameNewNameInput, cmd = m.renameNewNameInput.Update(msg)
			}

			return m, cmd
		}

		if m.viewFileView {
			switch msg.String() {
			case "esc", "q":
				m.viewFileView = false
				m.viewFilePath = ""
				m.viewFilePathInput.Reset()
				m.status = ""
				return m, nil
			}

			var cmd tea.Cmd
			m.viewFileViewport, cmd = m.viewFileViewport.Update(msg)
			return m, cmd
		}

		if m.editFileView {
			if m.savingFile {
				return m, nil
			}

			switch msg.String() {
			case "ctrl+s":
				m.savingFile = true
				m.status = "Saving file..."

				return m, saveFile(
					m.rootPath,
					m.editFilePath,
					m.editFileContent.Value(),
				)

			case "esc":
				m.editFileView = false
				m.status = ""
				return m, nil
			}

			var cmd tea.Cmd
			m.editFileContent, cmd = m.editFileContent.Update(msg)
			return m, cmd
		}

		if m.editFilePathView {
			if m.loadingFile {
				return m, nil
			}
			switch msg.String() {
			case "esc":
				m.editFilePathView = false
				m.status = ""
				return m, nil

			case "enter":
				path := strings.TrimSpace(m.editFilePathInput.Value())
				if path == "" {
					m.status = "Please enter a file path."
					return m, nil
				}

				m.loadingFile = true
				m.status = "Loading file..."
				return m, loadFile(m.rootPath, path)
			default:
				var cmd tea.Cmd
				m.editFilePathInput, cmd = m.editFilePathInput.Update(msg)
				return m, cmd
			}
		}

		if m.confirmDelete {
			switch msg.String() {
			case "esc", "q":
				m.confirmDelete = false
				m.pendingDelete = ""
				m.pendingDeleteType = ""
				return m, nil

			case "up", "w", "down", "s", "tab":
				m.confirmSelected = 1 - m.confirmSelected

			case "enter":
				if m.confirmSelected == 0 {
					m.confirmDelete = false
					m.pendingDelete = ""
					m.pendingDeleteType = ""
					return m, nil
				}

				m.confirmDelete = false

				switch m.pendingDeleteType {
				case "file":
					m.deletingFile = true
					m.status = "Deleting files..."
					return m, deleteFile(m.rootPath, m.pendingDelete)

				case "directory":
					m.deletingDir = true
					m.status = "Deleting directories..."
					return m, deleteDir(m.rootPath, m.pendingDelete)
				}
			}

			return m, nil
		}

		if m.deleteFileView {
			if m.deletingFile {
				if msg.String() == "esc" {
					m.deleteFileView = false
					m.deleteFileInput.Blur()
					m.status = ""
				}
				return m, nil
			}

			switch msg.String() {
			case "esc", "q":
				m.deleteFileView = false
				m.deleteFileInput.Blur()
				m.status = ""
				return m, nil

			case "enter":
				name := strings.TrimSpace(m.deleteFileInput.Value())

				if name == "" {
					m.status = "Please enter file names."
					return m, nil
				}

				m.pendingDeleteType = "file"
				m.pendingDelete = name
				m.confirmDelete = true
				m.configSelected = 0
				return m, nil
			}

			var cmd tea.Cmd
			m.deleteFileInput, cmd = m.deleteFileInput.Update(msg)
			return m, cmd
		}

		if m.deleteDirView {
			if m.deletingDir {
				if msg.String() == "esc" {
					m.deleteDirView = false
					m.deleteDirInput.Blur()
					m.status = ""
				}
				return m, nil
			}

			switch msg.String() {
			case "esc", "q":
				m.deleteDirView = false
				m.deleteDirInput.Blur()
				m.status = ""
				return m, nil

			case "enter":
				name := strings.TrimSpace(m.deleteDirInput.Value())

				if name == "" {
					m.status = "Please enter directory names."
					return m, nil
				}

				m.pendingDelete = name
				m.pendingDeleteType = "directory"
				m.confirmDelete = true
				m.configSelected = 0
				return m, nil
			}

			var cmd tea.Cmd
			m.deleteDirInput, cmd = m.deleteDirInput.Update(msg)
			return m, cmd
		}

		if m.createDirView {
			if m.creatingDir {
				if msg.String() == "esc" {
					m.createDirView = false
					m.createDirInput.Blur()
					m.status = ""
				}
				return m, nil
			}

			switch msg.String() {
			case "esc", "q":
				m.createDirView = false
				m.createDirInput.Blur()
				m.status = ""
				return m, nil

			case "enter":
				name := strings.TrimSpace(m.createDirInput.Value())

				if name == "" {
					m.status = "Please enter directory names."
					return m, nil
				}

				m.creatingDir = true
				m.status = "Creating directories..."
				return m, createDir(m.rootPath, name)
			}

			var cmd tea.Cmd
			m.createDirInput, cmd = m.createDirInput.Update(msg)
			return m, cmd
		}

		if m.createFileView {
			if m.creatingFile {
				if msg.String() == "esc" {
					m.createFileView = false
					m.createFileInput.Blur()
					m.status = ""
				}
				return m, nil
			}

			switch msg.String() {
			case "esc", "q":
				m.createFileView = false
				m.createFileInput.Blur()
				m.status = ""
				return m, nil

			case "enter":
				name := strings.TrimSpace(m.createFileInput.Value())

				if name == "" {
					m.status = "Please enter file names."
					return m, nil
				}

				m.creatingFile = true
				m.status = "Creating files..."
				return m, createFile(m.rootPath, name)
			}

			var cmd tea.Cmd
			m.createFileInput, cmd = m.createFileInput.Update(msg)
			return m, cmd
		}

		if m.findResultsView {
			switch msg.String() {
			case "esc":
				m.findResultsView = false
				return m, nil
			}

			var cmd tea.Cmd
			m.findViewport, cmd = m.findViewport.Update(msg)
			return m, cmd
		}

		if m.findView {
			if m.searching {
				return m, nil
			}
			switch msg.String() {
			case "esc", "q":
				m.findView = false
				m.findInput.Blur()
				m.status = ""
				return m, nil

			case "enter":
				pattern := strings.TrimSpace(m.findInput.Value())
				if pattern == "" {
					m.status = "Please enter a search pattern"
					return m, nil
				}

				m.searching = true
				m.status = "Searching..."
				return m, searchFiles(m.rootPath, pattern)
			}

			var cmd tea.Cmd
			m.findInput, cmd = m.findInput.Update(msg)
			return m, cmd
		}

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
				m.findView = true
				m.findInput.SetValue("")
				m.findInput.Focus()
				m.status = ""

				return m, textinput.Blink

			case "Create File":
				m.createFileView = true
				m.createFileInput.SetValue("")
				m.createFileInput.Focus()
				m.status = ""

				return m, textinput.Blink

			case "Create Directory":
				m.createDirView = true
				m.createDirInput.SetValue("")
				m.createDirInput.Focus()
				m.status = ""

				return m, textinput.Blink

			case "Delete File":
				m.deleteFileView = true
				m.deleteFileInput.SetValue("")
				m.deleteFileInput.Focus()
				m.status = ""

				return m, textinput.Blink

			case "Delete Directory":
				m.deleteDirView = true
				m.deleteDirInput.SetValue("")
				m.deleteDirInput.Focus()
				m.status = ""

				return m, textinput.Blink

			case "Edit File":
				m.editFilePathView = true
				m.editFilePathInput.SetValue("")
				m.editFilePathInput.Focus()
				m.status = ""
				return m, textinput.Blink

			case "View File":
				m.viewFilePathView = true
				m.viewFilePathInput.SetValue("")
				m.viewFilePathInput.Focus()
				m.status = ""

				return m, textinput.Blink

			case "Rename File":
				m.renameView = true
				m.renameKind = "file"
				m.renameStep = 0
				m.renameSourceInput.SetValue("")
				m.renameNewNameInput.SetValue("")
				m.renameSourceInput.Focus()
				m.status = ""
				return m, textinput.Blink

			case "Rename Directory":
				m.renameView = true
				m.renameKind = "directory"
				m.renameStep = 0
				m.renameSourceInput.SetValue("")
				m.renameNewNameInput.SetValue("")
				m.renameSourceInput.Focus()
				m.status = ""
				return m, textinput.Blink

			case "Exit":
				return m, tea.Quit
			}
		}
	}

	return m, nil
}

func (m model) View() string {
	if m.viewFileView {
		return m.viewFile()
	}

	if m.viewFilePathView {
		return m.viewFilePathFunc()
	}

	if m.renameView {
		return m.viewRename()
	}

	if m.editFileView {
		return m.viewEditFile()
	}

	if m.editFilePathView {
		return m.viewEditFilePath()
	}

	if m.confirmDelete {
		return m.viewConfirmDelete()
	}
	if m.deleteDirView {
		return m.viewDeleteDir()
	}

	if m.deleteFileView {
		return m.viewDeleteFile()
	}

	if m.createDirView {
		return m.viewCreateDir()
	}
	if m.createFileView {
		return m.viewCreateFile()
	}

	if m.findResultsView {
		return m.viewFindResults()
	}

	if m.findView {
		return m.viewFind()
	}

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
