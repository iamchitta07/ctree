package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

type rootConfig struct {
	path    string
	verbose bool
	noColor bool
}

var version = "dev"

func newRootCmd() *cobra.Command {
	config := &rootConfig{}

	var rootCmd = &cobra.Command{
		Use:     "ctree",
		Short:   "A cross-platform filesystem explorer and manager",
		Long:    "ctree is a cross-platform CLI tool for exploring, searching, creating, deleting, viewing, and editing files and directories.",
		Version: version,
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
		false,
		"Disable ANSI color output",
	)

	rootCmd.AddCommand(newTreeCmd(config))
	rootCmd.AddCommand(newFindCmd(config)) // TODO
	rootCmd.AddCommand(newCreateCmd(config))
	rootCmd.AddCommand(newDeleteCmd(config))
	rootCmd.AddCommand(newEditCmd(config))
	rootCmd.AddCommand(newRenameCmd(config))
	rootCmd.AddCommand(newTUICmd(config))

	return rootCmd
}

func Execute() error {
	return newRootCmd().Execute()
}
