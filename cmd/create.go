package cmd

import (
	"fmt"

	"github.com/iamchitta07/ctree/internal/fs"
	"github.com/spf13/cobra"
)

func newCreateCmd(cfg *rootConfig) *cobra.Command {
	var (
		files       []string
		directories []string
		force       bool
		content     string
		noParents   bool
	)
	createCmd := &cobra.Command{
		Use:   "create",
		Short: "Create a file or a diectory",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 0 {
				return fmt.Errorf("%w: use --file or --dir to specify create targets", errUsage)
			}
			if len(files)+len(directories) == 0 {
				return fmt.Errorf("%w: at least one --file or --dir target is required", errUsage)
			}
			for _, name := range files {
				if err := fs.CreateFileWithOptions(cfg.path, name, force, !noParents, content); err != nil {
					return err
				}
				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Created file: %s\n", name); err != nil {
					return err
				}
			}
			for _, name := range directories {
				if err := fs.CreateDirAll(cfg.path, name); err != nil {
					return err
				}
				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Created directory: %s\n", name); err != nil {
					return err
				}
			}
			return nil
		},
	}
	createCmd.Flags().StringSliceVarP(&files, "file", "f", nil, "Create one or more files")
	createCmd.Flags().StringSliceVarP(&directories, "dir", "d", nil, "Create one or more directories recursively")
	createCmd.Flags().BoolVarP(&force, "force", "F", false, "Overwrite existing files")
	createCmd.Flags().StringVarP(&content, "content", "c", "", "Initial content for created files")
	createCmd.Flags().BoolVar(&noParents, "no-parents", false, "Do not create missing parent directories")

	fileCmd := &cobra.Command{
		Use:   "file <...path>",
		Short: "Create files",
		Args:  usageArgs(cobra.MinimumNArgs(1)),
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
		Args:  usageArgs(cobra.MinimumNArgs(1)),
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
