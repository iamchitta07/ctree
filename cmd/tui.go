package cmd

import (
	"github.com/iamchitta07/ctree/internal/tui"
	"github.com/spf13/cobra"
)

func newTUICmd(cfg *rootConfig) *cobra.Command {
	tuiCmd := &cobra.Command{
		Use:   "tui",
		Short: "Launch the interactive terminal interface",
		Long:  "Launch the interactive terminal interface for browsing and managing files.",
		Args:  usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, args []string) error {
			return tui.Run(cfg.path)
		},
	}
	return tuiCmd
}
