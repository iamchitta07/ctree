package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/iamchitta07/ctree/internal/fs"
	"github.com/iamchitta07/ctree/internal/render"
	"github.com/spf13/cobra"
)

func newTreeCmd(cfg *rootConfig) *cobra.Command {
	var (
		depth          int
		excludes       []string
		includesHidden bool
		dirsOnly       bool
		showSize       bool
		gitIgnore      bool
		export         bool
		output         string
	)

	treeCmd := &cobra.Command{
		Use:   "tree [path]",
		Short: "Display the directory tree",
		Long:  "Display a structured tree representation of a directory.",
		Args:  usageArgs(cobra.MaximumNArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			if depth < -1 {
				return fmt.Errorf("%w: --depth must be -1 or greater", errUsage)
			}
			rootPath := cfg.path

			// If any path(argument) is provided it will get override with the root path
			if len(args) == 1 {
				rootPath = args[0]
			}

			options := fs.TreeOptions{
				Root:          rootPath,
				Depth:         depth,
				Excludes:      excludes,
				IncludeHidden: includesHidden,
				DirsOnly:      dirsOnly,
				ShowSize:      showSize,
				GitIgnore:     gitIgnore,
			}

			tree, err := fs.BuildTree(options)

			if err != nil {
				return fmt.Errorf("Tree command: %w", err)
			}

			content := render.Render(tree)

			if _, err = fmt.Fprint(cmd.OutOrStdout(), content); err != nil {
				return fmt.Errorf("Display tree: %w", err)
			}

			if export {
				outputPath := output

				if !filepath.IsAbs(outputPath) { // Check wether it is absolute path or not, if not means relative path
					outputPath = filepath.Join(tree.Root.Path, outputPath) // Joining the relative output path with the root path
				}

				if err := fs.ExportTreeWithinRoot(tree.Root.Path, outputPath, content); err != nil {
					return fmt.Errorf("Export tree: %w", err)
				}

				if _, err = fmt.Fprintf(cmd.ErrOrStderr(), "Tree exported to: %s\n", outputPath); err != nil {
					return fmt.Errorf("Report export status: %w", err)
				}
			}

			return nil
		},
	}

	treeCmd.Flags().IntVarP(&depth, "depth", "d", -1, "Maximum directory depth (-1 for unlimited)")
	treeCmd.Flags().StringSliceVarP(&excludes, "exclude", "e", nil, "Exclude matching names (can be repeated)")
	treeCmd.Flags().BoolVarP(&includesHidden, "all", "a", false, "Include hidden files and directories")
	treeCmd.Flags().BoolVarP(&dirsOnly, "dirs-only", "D", false, "Show only directories")
	treeCmd.Flags().BoolVarP(&showSize, "size", "s", false, "Show file sizes")
	treeCmd.Flags().BoolVarP(&gitIgnore, "gitignore", "g", false, "Exclude patterns from the root .gitignore")
	treeCmd.Flags().BoolVarP(&export, "export", "x", false, "Export the tree to a file")
	treeCmd.Flags().StringVarP(&output, "output", "o", "ctree.txt", "Output filename when exporting")

	return treeCmd
}
