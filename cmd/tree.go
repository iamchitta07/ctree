package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newTreeCmd(cfg *rootConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "tree",
		Short: "Display the directory tree",
		Long:  "Display a structured tree representation of a directory.",

		Args: cobra.NoArgs,

		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintf(
				cmd.OutOrStdout(),
				"Tree command selected.\nTarget directory: %s\n",
				cfg.path,
			)
			return nil
		},
	}
}
