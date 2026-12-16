package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/iamchitta07/ctree/internal/fs"
)

type fileLoadedMsg struct {
	path    string
	content string
	err     error
}

type fileSavedMsg struct {
	path string
	err  error
}

func loadFile(rootPath, targetPath string) tea.Cmd {
	return func() tea.Msg {
		content, _, err := fs.ReadTextFile(rootPath, targetPath, 10*1024*1024)
		if err != nil {
			return fileLoadedMsg{
				err: fmt.Errorf("load file: %w", err),
			}
		}

		return fileLoadedMsg{
			path:    targetPath,
			content: string(content),
		}
	}
}

func saveFile(rootPath, targetPath, content string) tea.Cmd {
	return func() tea.Msg {
		err := fs.EditFile(rootPath, targetPath, content)
		if err != nil {
			return fileSavedMsg{
				path: targetPath,
				err:  fmt.Errorf("save file: %w", err),
			}
		}

		return fileSavedMsg{
			path: targetPath,
		}
	}
}
