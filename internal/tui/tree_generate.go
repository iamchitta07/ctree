package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/iamchitta07/ctree/internal/fs"
	"github.com/iamchitta07/ctree/internal/render"
)

type treeGeneratedMsg struct {
	output     string
	exportPath string
	err        error
	exportErr  error
}

type treeExportedMsg struct {
	path string
	err  error
}

func exportGeneratedTree(rootPath, outputName, content string) tea.Cmd {
	return func() tea.Msg {
		outputName = strings.TrimSpace(outputName)
		if outputName == "" {
			outputName = "ctree.txt"
		}
		outputPath := outputName
		if !filepath.IsAbs(outputPath) {
			outputPath = filepath.Join(rootPath, outputPath)
		}
		if err := fs.ExportTreeWithinRoot(rootPath, outputPath, content); err != nil {
			return treeExportedMsg{err: fmt.Errorf("Export tree: %w", err)}
		}
		return treeExportedMsg{path: outputPath}
	}
}

func generateTree(rootPath string, config treeConfig) tea.Cmd {
	return func() tea.Msg {
		tree, err := fs.BuildTree(fs.TreeOptions{
			Root:          rootPath,
			Depth:         config.depth,
			Excludes:      config.excludes,
			IncludeHidden: config.includeHidden,
			DirsOnly:      config.dirsOnly,
			ShowSize:      config.showSize,
			GitIgnore:     config.gitIgnore,
		})

		if err != nil {
			return treeGeneratedMsg{
				err: fmt.Errorf("Build directory tree: %w", err),
			}
		}

		output := render.Render(tree)

		result := treeGeneratedMsg{
			output: output,
		}

		if !config.export {
			return result
		}

		outputName := strings.TrimSpace(config.output)
		if outputName == "" {
			outputName = "ctree.txt"
		}

		outputPath := outputName
		if !filepath.IsAbs(outputPath) {
			outputPath = filepath.Join(rootPath, outputPath)
		}

		if err := fs.ExportTreeWithinRoot(rootPath, outputPath, output); err != nil {
			result.exportErr = fmt.Errorf("Export tree: %w", err)
			return result
		}

		result.exportPath = outputPath
		return result
	}
}
