package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/iamchitta07/ctree/internal/fs"
)

type viewedFileLoadedMsg struct {
	path    string
	content string
	err     error
}

func loadViewedFile(rootPath, targetPath string) tea.Cmd {
	return func() tea.Msg {
		content, err := fs.ReadFile(rootPath, targetPath)

		return viewedFileLoadedMsg{
			path:    targetPath,
			content: string(content),
			err:     err,
		}
	}
}
