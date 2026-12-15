package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/iamchitta07/ctree/internal/fs"
)

type entryRenamedMsg struct {
	oldPath string
	newName string
	err     error
}

func renameEntry(rootPath, sourcePath, newName string) tea.Cmd {
	return func() tea.Msg {
		err := fs.RenameEntry(rootPath, sourcePath, newName)
		if err != nil {
			return entryRenamedMsg{
				oldPath: sourcePath,
				newName: newName,
				err:     fmt.Errorf("rename entry: %w", err),
			}
		}

		return entryRenamedMsg{
			oldPath: sourcePath,
			newName: newName,
		}
	}
}
