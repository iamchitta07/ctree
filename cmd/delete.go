package cmd

import (
	"fmt"

	"github.com/iamchitta07/ctree/internal/fs"
	"github.com/spf13/cobra"
)

func newDeleteCmd(cfg *rootConfig) *cobra.Command {
	deleteCmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a file or directory",
	}

	fileCmd := &cobra.Command{
		Use:   "file <path>",
		Short: "Delete a file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := fs.DeleteFile(cfg.path, args[0]); err != nil {
				return err
			}

			_, err := fmt.Fprintf(cmd.OutOrStdout(), "Delete file: %s", args[0])

			return err
		},
	}

	var recursive bool

	dirCmd := &cobra.Command{
		Use:   "dir <path>",
		Short: "Delete a direcotry",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := fs.DeleteDir(cfg.path, args[0], recursive); err != nil {
				return err
			}

			_, err := fmt.Fprintf(cmd.OutOrStdout(), "Delete directory: %s", args[0])
			return err
		},
	}

	dirCmd.Flags().BoolVarP(&recursive, "recursive", "r", false, "Delete the directory and all its contents")

	deleteCmd.AddCommand(fileCmd, dirCmd)
	return deleteCmd
}
