package cmd

import "github.com/spf13/cobra"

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
		Long:    `ctree is a cross-platform CLI tool for exploring, searching, creating, deleting, viewing, and editing files and directories.`,
		Version: version,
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

	return rootCmd
}

func Execute() error {
	return newRootCmd().Execute()
}
