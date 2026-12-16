package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/iamchitta07/ctree/internal/fs"
	"github.com/iamchitta07/ctree/internal/render"
	"github.com/iamchitta07/ctree/internal/tui"
	"github.com/spf13/cobra"
)

func newFindCmd(cfg *rootConfig) *cobra.Command {
	var (
		includeHidden bool
		excludes      []string
		depth         int
		ignoreCase    bool
		searchType    string
		useRegex      bool
	)

	findCmd := &cobra.Command{
		Use:   "find <query> [path]",
		Short: "Find files and directories",
		Long:  "Search for files and directories by name within a target directory.",

		Args: usageArgs(cobra.RangeArgs(1, 2)),

		RunE: func(cmd *cobra.Command, args []string) error {
			if depth < -1 {
				return fmt.Errorf("%w: --depth must be -1 or greater", errUsage)
			}
			if searchType != "all" && searchType != "file" && searchType != "dir" {
				return fmt.Errorf("%w: --type must be file, dir, or all", errUsage)
			}
			rootPath := cfg.path
			if len(args) == 2 {
				rootPath = args[1]
			}

			absRoot, err := filepath.Abs(rootPath)
			if err != nil {
				return fmt.Errorf("resolve search root: %w", err)
			}

			findOptions := fs.FindOptions{
				Root:          absRoot,
				Pattern:       args[0],
				IncludeHidden: includeHidden,
				Excludes:      excludes,
				Depth:         depth,
				DepthSet:      cmd.Flags().Changed("depth"),
				Type:          searchType,
				Regex:         useRegex,
				IgnoreCase:    ignoreCase,
				IgnoreCaseSet: cmd.Flags().Changed("ignore-case"),
			}
			if isTerminal(cmd.InOrStdin()) && isTerminal(cmd.OutOrStdout()) {
				return tui.RunFind(absRoot, findOptions)
			}

			depthSet := cmd.Flags().Changed("depth")
			buildDepth := depth
			if !depthSet {
				buildDepth = -1
			}
			tree, err := fs.BuildTree(fs.TreeOptions{
				Root:          absRoot,
				Depth:         buildDepth,
				IncludeHidden: includeHidden,
				Excludes:      excludes,
			})
			if err != nil {
				return fmt.Errorf("build directory tree: %w", err)
			}

			results, err := fs.FindInTreeOptions(tree, findOptions)
			if err != nil {
				return fmt.Errorf("%w: find command: %v", errUsage, err)
			}

			highlighted := render.BuildHighlightSet(tree, results)

			noColor := cfg.noColor || !isTerminal(cmd.OutOrStdout())
			output := render.RenderWithHighlights(
				tree,
				highlighted,
				noColor,
			)

			if len(results) == 0 {
				if _, err := fmt.Fprintln(cmd.ErrOrStderr(), "No matches found."); err != nil {
					return fmt.Errorf("write search status: %w", err)
				}
			}

			if _, err := fmt.Fprint(cmd.OutOrStdout(), output); err != nil {
				return fmt.Errorf("write tree output: %w", err)
			}
			if noColor && len(results) > 0 {
				for _, result := range results {
					relativePath, err := filepath.Rel(absRoot, result.Path)
					if err != nil {
						return fmt.Errorf("resolve match path: %w", err)
					}
					if _, err := fmt.Fprintf(cmd.OutOrStdout(), "[MATCH] %s\n", relativePath); err != nil {
						return fmt.Errorf("write match path: %w", err)
					}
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
		&excludes,
		"exclude",
		"e",
		nil,
		"Exclude files and directories",
	)
	findCmd.Flags().IntVarP(&depth, "depth", "d", -1, "Maximum search depth (-1 for unlimited)")
	findCmd.Flags().BoolVarP(&ignoreCase, "ignore-case", "i", true, "Match names without regard to case")
	findCmd.Flags().StringVarP(&searchType, "type", "t", "all", "Match entry type: file, dir, or all")
	findCmd.Flags().BoolVarP(&useRegex, "regex", "r", false, "Treat the query as a regular expression")

	return findCmd
}
