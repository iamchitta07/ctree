package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/iamchitta07/ctree/internal/fs"
)

type fileDeletedMsg struct {
	path string
	err  error
}
type dirDeletedMsg struct {
	path string
	err  error
}

func deleteFile(rootPath, name string) tea.Cmd {
	return func() tea.Msg {
		names, err := parseBatchPaths(name)
		if err != nil {
			return fileDeletedMsg{err: err}
		}

		for _, fileName := range names {
			if err := fs.DeleteFile(rootPath, fileName); err != nil {
				return fileDeletedMsg{
					err: fmt.Errorf("Delete files: %w", err),
				}
			}
		}

		return fileDeletedMsg{
			path: name,
		}
	}
}

func deleteDir(rootPath, name string) tea.Cmd {
	return func() tea.Msg {
		names, err := parseBatchPaths(name)
		if err != nil {
			return dirDeletedMsg{err: err}
		}

		for _, dirName := range names {
			if err := fs.DeleteDir(rootPath, dirName, true); err != nil {
				return dirDeletedMsg{
					err: fmt.Errorf("Delete directories: %w", err),
				}
			}
		}
		return dirDeletedMsg{
			path: name,
		}
	}
}
