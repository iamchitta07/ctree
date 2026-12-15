package cmd

import (
	"fmt"
	"strings"

	"github.com/iamchitta07/ctree/internal/fs"
	"github.com/spf13/cobra"
)

func newDeleteCmd(cfg *rootConfig) *cobra.Command {
	var recursive, force, dryRun bool
	deleteCmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a file or directory",
		Args:  usageArgs(cobra.MinimumNArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, target := range args {
				isDir, err := fs.InspectDeleteTarget(cfg.path, target)
				if err != nil {
					return err
				}
				if dryRun {
					if isDir && !recursive {
						empty, err := fs.DirectoryIsEmpty(cfg.path, target)
						if err != nil {
							return err
						}
						if !empty {
							return fmt.Errorf("Refusing to delete non-empty directory %q without --recursive", target)
						}
					}
					if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Would delete: %s\n", target); err != nil {
						return err
					}
					continue
				}
				confirmed, err := confirmDelete(cmd, target, force)
				if err != nil {
					return err
				}
				if !confirmed {
					continue
				}
				if isDir {
					err = fs.DeleteDir(cfg.path, target, recursive)
				} else {
					err = fs.DeleteFile(cfg.path, target)
				}
				if err != nil {
					return err
				}
				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Deleted: %s\n", target); err != nil {
					return err
				}
			}
			return nil
		},
	}
	deleteCmd.PersistentFlags().BoolVarP(&recursive, "recursive", "r", false, "Delete directories and their contents")
	deleteCmd.PersistentFlags().BoolVarP(&force, "force", "f", false, "Skip interactive confirmation")
	deleteCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "List targets without deleting them")

	fileCmd := &cobra.Command{
		Use:   "file <...path>",
		Short: "Delete files",
		Args:  usageArgs(cobra.MinimumNArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, fileName := range args {
				if dryRun {
					isDir, err := fs.InspectDeleteTarget(cfg.path, fileName)
					if err != nil {
						return err
					}
					if isDir {
						return fmt.Errorf("Delete file target %q is a directory", fileName)
					}
					if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Would delete: %s\n", fileName); err != nil {
						return err
					}
					continue
				}
				confirmed, err := confirmDelete(cmd, fileName, force)
				if err != nil {
					return err
				}
				if !confirmed {
					continue
				}
				if err := fs.DeleteFile(cfg.path, fileName); err != nil {
					return err
				}

				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Delete file: %s", fileName); err != nil {
					return err
				}
			}

			return nil
		},
	}

	dirCmd := &cobra.Command{
		Use:   "dir <...path>",
		Short: "Delete direcotries",
		Args:  usageArgs(cobra.MinimumNArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, dirName := range args {
				if dryRun {
					isDir, err := fs.InspectDeleteTarget(cfg.path, dirName)
					if err != nil {
						return err
					}
					if !isDir {
						return fmt.Errorf("Delete dir target %q is not a directory", dirName)
					}
					if !recursive {
						empty, err := fs.DirectoryIsEmpty(cfg.path, dirName)
						if err != nil {
							return err
						}
						if !empty {
							return fmt.Errorf("Refusing to delete non-empty directory %q without --recursive", dirName)
						}
					}
					if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Would delete: %s\n", dirName); err != nil {
						return err
					}
					continue
				}
				confirmed, err := confirmDelete(cmd, dirName, force)
				if err != nil {
					return err
				}
				if !confirmed {
					continue
				}
				if err := fs.DeleteDir(cfg.path, dirName, recursive); err != nil {
					return err
				}

				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Delete directory: %s", dirName); err != nil {
					return err
				}
			}

			return nil
		},
	}

	deleteCmd.AddCommand(fileCmd, dirCmd)
	return deleteCmd
}

func confirmDelete(cmd *cobra.Command, target string, force bool) (bool, error) {
	if force || !isTerminal(cmd.InOrStdin()) || !isTerminal(cmd.OutOrStdout()) {
		return true, nil
	}
	if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "Permanently delete %q? [y/N] ", target); err != nil {
		return false, err
	}
	var answer string
	if _, err := fmt.Fscanln(cmd.InOrStdin(), &answer); err != nil {
		return false, fmt.Errorf("Read delete confirmation: %w", err)
	}
	return strings.EqualFold(answer, "y") || strings.EqualFold(answer, "yes"), nil
}
