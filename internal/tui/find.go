package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/iamchitta07/ctree/internal/fs"
)

func searchFiles(rootPath, pattern string) tea.Cmd {
	return searchFilesWithOptions(fs.FindOptions{Root: rootPath, Pattern: strings.TrimSpace(pattern)})
}

func searchFilesWithOptions(options fs.FindOptions) tea.Cmd {
	return func() tea.Msg {
		options.Pattern = strings.TrimSpace(options.Pattern)
		results, err := fs.Find(options)

		if err != nil {
			return findCompletedMsg{
				err: fmt.Errorf("search files: %w", err),
			}
		}

		return findCompletedMsg{
			results: results,
		}
	}
}
