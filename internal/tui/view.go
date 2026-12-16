package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/iamchitta07/ctree/internal/fs"
)

type viewedFileLoadedMsg struct {
	path    string
	content string
	err     error
}

func wrapViewerContent(content string, width int, wrap bool) string {
	if !wrap || width < 1 {
		return content
	}
	var builder strings.Builder
	for lineIndex, line := range strings.Split(content, "\n") {
		if lineIndex > 0 {
			builder.WriteByte('\n')
		}
		runes := []rune(line)
		for len(runes) > width {
			builder.WriteString(string(runes[:width]))
			builder.WriteByte('\n')
			runes = runes[width:]
		}
		builder.WriteString(string(runes))
	}
	return builder.String()
}

func loadViewedFile(rootPath, targetPath string) tea.Cmd {
	return func() tea.Msg {
		content, info, err := fs.ReadTextFile(rootPath, targetPath, 10*1024*1024)
		if info.Binary {
			err = fmt.Errorf("binary file (%d bytes, %s) cannot be shown as text", info.Size, info.MIMEType)
		}

		return viewedFileLoadedMsg{
			path:    targetPath,
			content: string(content),
			err:     err,
		}
	}
}
