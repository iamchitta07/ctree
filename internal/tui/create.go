package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/iamchitta07/ctree/internal/fs"
)

type fileCreatedMsg struct {
	path string
	err  error
}
type dirCreatedMsg struct {
	path string
	err  error
}

func createFile(rootPath, name string) tea.Cmd {
	return func() tea.Msg {
		names, err := parseBatchPaths(name)
		if err != nil {
			return fileCreatedMsg{err: err}
		}

		for _, fileName := range names {
			if err := fs.CreateFileWithOptions(rootPath, fileName, false, true, ""); err != nil {
				return fileCreatedMsg{
					err: fmt.Errorf("Create file: %w", err),
				}
			}
		}

		return fileCreatedMsg{
			path: name,
		}
	}
}

func createDir(rootPath, name string) tea.Cmd {
	return func() tea.Msg {
		names, err := parseBatchPaths(name)
		if err != nil {
			return dirCreatedMsg{err: err}
		}

		for _, dirName := range names {
			if err := fs.CreateDirAll(rootPath, dirName); err != nil {
				return dirCreatedMsg{
					err: fmt.Errorf("Create directory: %w", err),
				}
			}
		}
		return dirCreatedMsg{
			path: name,
		}
	}
}
