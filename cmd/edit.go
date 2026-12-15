package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/iamchitta07/ctree/internal/fs"
	"github.com/iamchitta07/ctree/internal/tui"
	"github.com/spf13/cobra"
)

func newEditCmd(cfg *rootConfig) *cobra.Command {
	var content string
	var create, external, noBackup bool
	editCmd := &cobra.Command{
		Use:   "edit <path>",
		Short: "Edit a text file",
		Long:  "Open the built-in terminal editor, or replace file content with --content.",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			hasContent := cmd.Flags().Changed("content")
			if hasContent && external {
				return fmt.Errorf("%w: --content and --external cannot be used together", errUsage)
			}
			if !hasContent && !external && (!isTerminal(cmd.InOrStdin()) || !isTerminal(cmd.OutOrStdout())) {
				return fmt.Errorf("%w: interactive editing requires a terminal; use --content for scripted edits", errUsage)
			}
			if create {
				if err := fs.EnsureFile(cfg.path, args[0]); err != nil {
					return fmt.Errorf("Create file for editing: %w", err)
				}
			}
			if hasContent {
				var err error
				if noBackup {
					err = fs.EditFileInPlace(cfg.path, args[0], content)
				} else {
					err = fs.EditFile(cfg.path, args[0], content)
				}
				if err != nil {
					return err
				}
				_, err = fmt.Fprintf(cmd.OutOrStdout(), "Updated file: %s\n", args[0])
				return err
			}
			if external {
				return runExternalEditor(cmd, cfg.path, args[0])
			}
			return tui.RunEditor(cfg.path, args[0])
		},
	}
	editCmd.Flags().BoolVarP(&create, "create", "c", false, "Create the file if it does not exist")
	editCmd.Flags().BoolVarP(&external, "external", "E", false, "Open the file in $VISUAL or $EDITOR")
	editCmd.Flags().BoolVar(&noBackup, "no-backup", false, "Write directly instead of using an atomic replacement")
	editCmd.Flags().StringVar(&content, "content", "", "Replace the file contents (scriptable mode)")
	return editCmd
}

func runExternalEditor(cmd *cobra.Command, root, target string) error {
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if editor == "" {
		if filepath.Separator == '\\' {
			editor = "notepad.exe"
		} else {
			editor = "vi"
		}
	}
	path := target
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	process := exec.CommandContext(cmd.Context(), editor, path)
	process.Stdin = cmd.InOrStdin()
	process.Stdout = cmd.OutOrStdout()
	process.Stderr = cmd.ErrOrStderr()
	if err := process.Run(); err != nil {
		return fmt.Errorf("Run external editor %q: %w", editor, err)
	}
	return nil
}
