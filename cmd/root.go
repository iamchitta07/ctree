package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/iamchitta07/ctree/internal/tui"
	"github.com/spf13/cobra"
)

type rootConfig struct {
	path    string
	verbose bool
	noColor bool
}

var version = "dev"

func newRootCmd() *cobra.Command {
	config := &rootConfig{noColor: os.Getenv("NO_COLOR") != ""}

	var rootCmd = &cobra.Command{
		Use:           "ctree",
		Short:         "A cross-platform filesystem explorer and manager",
		Long:          "ctree is a cross-platform CLI tool for exploring, searching, creating, deleting, viewing, and editing files and directories.",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if isTerminal(cmd.InOrStdin()) && isTerminal(cmd.OutOrStdout()) {
				return tui.Run(config.path)
			}
			return cmd.Help()
		},
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			absPath, err := filepath.Abs(config.path)
			if err != nil {
				return fmt.Errorf("Resolve target path: %w", err)
			}

			info, err := os.Stat(absPath)
			if err != nil {
				return fmt.Errorf("Access target directory: %w", err)
			}

			if !info.IsDir() {
				return fmt.Errorf("Target path %q is not a directory", absPath)
			}

			config.path = absPath
			return nil
		},
	}
	rootCmd.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return fmt.Errorf("%w: %v", errUsage, err)
	})

	rootCmd.PersistentFlags().StringVarP(
		&config.path,
		"path",
		"p",
		".",
		"Target working directory",
	)

	rootCmd.PersistentFlags().BoolVarP(
		&config.verbose,
		"verbose",
		"v",
		false,
		"Enable detailed operational output",
	)

	rootCmd.PersistentFlags().BoolVar(
		&config.noColor,
		"no-color",
		config.noColor,
		"Disable ANSI color output",
	)

	rootCmd.AddCommand(newTreeCmd(config))
	rootCmd.AddCommand(newFindCmd(config))
	rootCmd.AddCommand(newCreateCmd(config))
	rootCmd.AddCommand(newDeleteCmd(config))
	rootCmd.AddCommand(newEditCmd(config))
	rootCmd.AddCommand(newRenameCmd(config))
	rootCmd.AddCommand(newTUICmd(config))
	rootCmd.AddCommand(newViewCmd(config))

	return rootCmd
}

func isTerminal(value any) bool {
	file, ok := value.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func Execute() error {
	return newRootCmd().Execute()
}
