package cmd

import (
	"fmt"

	"github.com/iamchitta07/ctree/internal/fs"
	"github.com/spf13/cobra"
)

func newCreateCmd(cfg *rootConfig) *cobra.Command {
	createCmd := &cobra.Command{
		Use:   "create",
		Short: "Create a file or a diectory",
	}

	fileCmd := &cobra.Command{
		Use:   "file <path>",
		Short: "Create a file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := fs.CreateFile(cfg.path, args[0]); err != nil {
				return err
			}

			_, err := fmt.Fprintf(cmd.OutOrStdout(), "Create file: %s\n", args[0])

			return err
		},
	}

	dirCmd := &cobra.Command{
		Use:   "dir <path>",
		Short: "Create a directory",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := fs.CreateDir(cfg.path, args[0]); err != nil {
				return err
			}

			_, err := fmt.Fprintf(cmd.OutOrStdout(), "Create drectory: %s", args[0])
			return err
		},
	}

	createCmd.AddCommand(fileCmd, dirCmd)
	return createCmd
}
