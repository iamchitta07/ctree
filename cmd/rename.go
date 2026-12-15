package cmd

import (
	"fmt"

	"github.com/iamchitta07/ctree/internal/fs"
	"github.com/spf13/cobra"
)

func newRenameCmd(cfg *rootConfig) *cobra.Command {
	renameCmd := &cobra.Command{
		Use:   "rename <source> <new-name>",
		Short: "Rename a file or directory",
		Long:  "Rename an existing file or directory within its current parent directory",
		Args:  usageArgs(cobra.ExactArgs(2)),
		RunE: func(cmd *cobra.Command, args []string) error {
			source := args[0]
			newName := args[1]

			if err := fs.RenameEntry(cfg.path, source, newName); err != nil {
				return err
			}

			_, err := fmt.Fprintf(cmd.OutOrStdout(), "Rename %s to %s\n", source, newName)
			return err
		},
	}
	return renameCmd
}
