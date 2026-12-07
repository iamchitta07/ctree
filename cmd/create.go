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
		Use:   "file <...path>",
		Short: "Create files",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, fileName := range args {
				if err := fs.CreateFile(cfg.path, fileName); err != nil {
					return err
				}

				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Create file: %s\n", fileName); err != nil {
					return err
				}
			}

			return nil
		},
	}

	dirCmd := &cobra.Command{
		Use:   "dir <...path>",
		Short: "Create directories",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, dirName := range args {
				if err := fs.CreateDir(cfg.path, dirName); err != nil {
					return err
				}

				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Create directory: %s\n", dirName); err != nil {
					return err
				}
			}

			return nil
		},
	}

	createCmd.AddCommand(fileCmd, dirCmd)
	return createCmd
}
