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
		Use:   "file <...path>",
		Short: "Delete files",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, fileName := range args {
				if err := fs.DeleteFile(cfg.path, fileName); err != nil {
					return err
				}

				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Delete file: %s", fileName); err != nil {
					return err
				}
			}

			return nil
		},
	}

	var recursive bool

	dirCmd := &cobra.Command{
		Use:   "dir <...path>",
		Short: "Delete direcotries",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, dirName := range args {
				if err := fs.DeleteDir(cfg.path, dirName, recursive); err != nil {
					return err
				}

				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Delete directory: %s", dirName); err != nil {
					return err
				}
			}
			
			return nil
		},
	}

	dirCmd.Flags().BoolVarP(&recursive, "recursive", "r", false, "Delete the directory and all its contents")

	deleteCmd.AddCommand(fileCmd, dirCmd)
	return deleteCmd
}
