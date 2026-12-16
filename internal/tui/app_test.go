package tui

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/iamchitta07/ctree/internal/fs"
)

func TestFindResultNavigationAndActions(t *testing.T) {
	m := initialModel(t.TempDir())
	m.findResultsView = true
	m.findResults = []fs.FindResult{
		{Name: "one.txt", Path: "one.txt"},
		{Name: "two.txt", Path: "two.txt"},
	}
	m.findViewport.SetContent(renderFindResultsAt(m.findResults, 0))

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(model)
	if m.findSelected != 1 {
		t.Fatalf("selected result = %d, want 1", m.findSelected)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(model)
	if !m.findActionView {
		t.Fatal("Enter should open the selected result actions")
	}
	if !strings.Contains(m.View(), "two.txt") || !strings.Contains(m.View(), "Edit File") {
		t.Fatalf("action view does not describe the selected result:\n%s", m.View())
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(model)
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(model)
	if !m.loadingViewFile || cmd == nil {
		t.Fatal("View File action should start the asynchronous load")
	}
}

func TestFindResultDeleteActionOpensConfirmation(t *testing.T) {
	m := initialModel(t.TempDir())
	pathWithSpaces := filepath.Join("folder with spaces", "folder")
	m.findResults = []fs.FindResult{{Name: "folder", Path: pathWithSpaces, IsDir: true}}
	m.findResultsView = true
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(model)
	if !m.confirmDelete || m.pendingDeleteType != "directory" || m.pendingDelete != strconv.Quote(pathWithSpaces) {
		t.Fatalf("unexpected delete confirmation state: %#v", m)
	}
}

func TestFindAsyncCompletionAndErrorStates(t *testing.T) {
	m := initialModel(t.TempDir())
	m.searching = true
	updated, _ := m.Update(findCompletedMsg{
		results: []fs.FindResult{{Name: "match", Path: "match"}},
	})
	m = updated.(model)
	if m.searching || !m.findResultsView || m.findSelected != 0 {
		t.Fatalf("successful search did not enter the results state: %#v", m)
	}

	m.searching = true
	updated, _ = m.Update(findCompletedMsg{err: errTestSearch})
	m = updated.(model)
	if m.searching || m.findResultsView || m.status == "" {
		t.Fatalf("failed search did not enter the error state: %#v", m)
	}
}

func TestWindowResizeKeepsPositiveViewportDimensions(t *testing.T) {
	m := initialModel(t.TempDir())
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 1, Height: 1})
	m = updated.(model)
	if m.treeViewport.Width < 1 || m.treeViewport.Height < 1 ||
		m.viewFileViewport.Width < 1 || m.viewFileViewport.Height < 1 {
		t.Fatalf("viewport dimensions must remain positive after a tiny resize")
	}
}

func TestTreeOutputFindAndExportActions(t *testing.T) {
	root := t.TempDir()
	m := initialModel(root)
	m.treeOutputView = true
	m.treeOutput = "tree output\n"
	m.config.output = "tree.txt"
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}})
	m = updated.(model)
	if cmd == nil || !m.exportingTree {
		t.Fatal("E should start the asynchronous export")
	}
	updated, _ = m.Update(cmd())
	m = updated.(model)
	content, err := os.ReadFile(filepath.Join(root, "tree.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != m.treeOutput || m.exportingTree {
		t.Fatalf("exported content = %q, exporting = %v", content, m.exportingTree)
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	m = updated.(model)
	if !m.findView {
		t.Fatal("F should open find from tree output")
	}
}

func TestEditorUnsavedExitPromptAndDiscard(t *testing.T) {
	m := initialModel(t.TempDir())
	m.editFileView = true
	m.editSavedContent = "original"
	m.editFileContent.SetValue("original")
	_ = m.editFileContent.Focus()
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = updated.(model)
	if !m.editModified {
		t.Fatal("typing should mark the file modified")
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(model)
	if !m.editorExitPrompt {
		t.Fatal("exiting with changes should show a confirmation prompt")
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(model)
	if m.editFileView || m.editorExitPrompt {
		t.Fatal("Discard should close the editor and its prompt")
	}
}

func TestEditorSaveUsesAtomicFilesystemOperation(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "notes.txt")
	if err := os.WriteFile(path, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	m := initialModel(root)
	m.editFileView = true
	m.editFilePath = "notes.txt"
	m.editSavedContent = "old"
	m.editFileContent.SetValue("new")
	m.editModified = true
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = updated.(model)
	if cmd == nil || !m.savingFile {
		t.Fatal("Ctrl+S should start an asynchronous save")
	}
	updated, _ = m.Update(cmd())
	m = updated.(model)
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "new" || m.editModified {
		t.Fatalf("saved content = %q, modified = %v", content, m.editModified)
	}
}

var errTestSearch = errors.New("search failed")
