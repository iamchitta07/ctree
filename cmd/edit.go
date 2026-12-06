package cmd

import (
	"fmt"

	"github.com/iamchitta07/ctree/internal/fs"
	"github.com/spf13/cobra"
)

func newEditCmd(cfg *rootConfig) *cobra.Command {
	var content string

	editCmd := &cobra.Command{
		Use:   "edit <path>",
		Short: "Replace the content of an existing file",
		Long:  "Replace the entire contents of an existing file with the supplied content.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !cmd.Flags().Changed("content") {
				return fmt.Errorf("the --content flag is required")
			}

			if err := fs.EditFile(cfg.path, args[0], content); err != nil {
				return err
			}

			_, err := fmt.Fprintf(cmd.OutOrStdout(), "Update file: %s\n", args[0])

			return err
		},
	}

	editCmd.Flags().StringVar(
		&content,
		"content",
		"",
		"New content to write into the file.",
	)

	return editCmd
}
