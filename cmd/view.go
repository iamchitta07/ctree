package cmd

import (
	"fmt"

	"github.com/iamchitta07/ctree/internal/fs"
	"github.com/spf13/cobra"
)

func newViewCmd(cfg *rootConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "view <path>",
		Short: "View the contents of a file",
		Long:  "Read and display a file's contents without modifying it.",
		Args:  cobra.ExactArgs(1),

		RunE: func(cmd *cobra.Command, args []string) error {
			content, err := fs.ReadFile(cfg.path, args[0])
			if err != nil {
				return fmt.Errorf("view file: %w", err)
			}

			_, err = cmd.OutOrStdout().Write(content)
			if err != nil {
				return fmt.Errorf("write file contents: %w", err)
			}

			return nil
		},
	}
}
