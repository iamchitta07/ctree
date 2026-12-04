package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/iamchitta07/ctree/internal/fs"
	"github.com/spf13/cobra"
)

func newFindCmd(cfg *rootConfig) *cobra.Command {
	var (
		includeHidden bool
		exlcudes      []string
	)

	findCmd := &cobra.Command{
		Use:   "find <pattern>",
		Short: "Find files and directories",
		Long:  "Search for files and directories by name within a target directory.",

		Args: cobra.ExactArgs(1),

		RunE: func(cmd *cobra.Command, args []string) error {
			rootPath := cfg.path

			absRoot, err := filepath.Abs(rootPath)
			if err != nil {
				return fmt.Errorf("resolve search root: %w", err)
			}

			options := fs.FindOptions{
				Root:          absRoot,
				Pattern:       args[0],
				IncludeHidden: includeHidden,
				Excludes:      exlcudes,
			}

			results, err := fs.Find(options)

			if err != nil {
				return fmt.Errorf("find command: %w", err)
			}

			if len(results) == 0 {
				_, err := fmt.Fprintln(cmd.OutOrStderr(), "No matches found.")
				return err
			}

			for _, result := range results {
				resultType := "[FILE]"

				if result.IsSymlink {
					resultType = "[LINK]"
				} else if result.IsDir {
					resultType = "[DIR]"
				}

				relativePath, err := filepath.Rel(absRoot, result.Path)
				if err != nil {
					return fmt.Errorf("resolve result path: %w", err)
				}

				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n", resultType, relativePath); err != nil {
					return fmt.Errorf("write search result: %w", err)
				}
			}
			return nil
		},
	}

	findCmd.Flags().BoolVarP(
		&includeHidden,
		"all",
		"a",
		false,
		"Include hidden files and directories",
	)
	findCmd.Flags().StringSliceVarP(
		&exlcudes,
		"exclude",
		"e",
		nil,
		"Exclude files and directories",
	)
	return findCmd
}
