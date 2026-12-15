package cmd

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/iamchitta07/ctree/internal/fs"
	"github.com/iamchitta07/ctree/internal/tui"
	"github.com/spf13/cobra"
)

func newViewCmd(cfg *rootConfig) *cobra.Command {
	var lineNumbers, raw, wrap bool
	var lineRange string
	var head, tail int
	viewCmd := &cobra.Command{
		Use:   "view <path>",
		Short: "View the contents of a file",
		Long:  "Read and display a file's contents without modifying it.",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !raw && head == 0 && tail == 0 && lineRange == "" && !lineNumbers &&
				isTerminal(cmd.InOrStdin()) && isTerminal(cmd.OutOrStdout()) {
				return tui.RunViewer(cfg.path, args[0], wrap)
			}
			if head < 0 || tail < 0 {
				return fmt.Errorf("%w: --head and --tail must be zero or greater", errUsage)
			}
			if head > 0 && tail > 0 {
				return fmt.Errorf("%w: --head and --tail cannot be used together", errUsage)
			}
			start, end, err := parseLineRange(lineRange)
			if err != nil {
				return fmt.Errorf("%w: %v", errUsage, err)
			}
			if lineRange != "" && (head > 0 || tail > 0) {
				return fmt.Errorf("%w: --lines cannot be combined with --head or --tail", errUsage)
			}

			file, info, err := fs.OpenRegularFile(cfg.path, args[0])
			if err != nil {
				return fmt.Errorf("View file: %w", err)
			}
			defer file.Close()

			sample, err := io.ReadAll(io.LimitReader(file, 512))
			if err != nil {
				return fmt.Errorf("Inspect file content: %w", err)
			}
			if fs.IsBinary(sample) {
				mimeType := http.DetectContentType(sample)
				_, err := fmt.Fprintf(cmd.OutOrStdout(), "Binary file: %s (%d bytes, %s)\n", args[0], info.Size(), mimeType)
				return err
			}
			if _, err := file.Seek(0, io.SeekStart); err != nil {
				return fmt.Errorf("Rewind file: %w", err)
			}

			if head == 0 && tail == 0 && start == 0 && !lineNumbers {
				if _, err := io.Copy(cmd.OutOrStdout(), file); err != nil {
					return fmt.Errorf("Write file contents: %w", err)
				}
				return nil
			}
			if tail > 0 {
				return writeTail(cmd, file, tail, lineNumbers)
			}
			return writeSelectedLines(cmd, file, start, end, head, lineNumbers)
		},
	}
	viewCmd.Flags().BoolVarP(&lineNumbers, "line-numbers", "n", false, "Prefix output with line numbers")
	viewCmd.Flags().StringVarP(&lineRange, "lines", "l", "", "Display an inclusive line range, such as 10:50")
	viewCmd.Flags().IntVar(&head, "head", 0, "Display the first N lines")
	viewCmd.Flags().IntVar(&tail, "tail", 0, "Display the last N lines")
	viewCmd.Flags().BoolVarP(&raw, "raw", "r", false, "Write unformatted file contents")
	viewCmd.Flags().BoolVarP(&wrap, "wrap", "w", true, "Wrap long lines in the interactive viewer")
	return viewCmd
}

func parseLineRange(value string) (int, int, error) {
	if value == "" {
		return 0, 0, nil
	}
	parts := strings.Split(value, ":")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("Line range must use start:end format")
	}
	start, err := strconv.Atoi(parts[0])
	if err != nil || start < 1 {
		return 0, 0, fmt.Errorf("Line range start must be a positive integer")
	}
	end, err := strconv.Atoi(parts[1])
	if err != nil || end < start {
		return 0, 0, fmt.Errorf("Line range end must be an integer greater than or equal to the start")
	}
	return start, end, nil
}

func writeSelectedLines(cmd *cobra.Command, file io.Reader, start, end, head int, lineNumbers bool) error {
	reader := bufio.NewReader(file)
	line := 0
	for {
		text, err := reader.ReadString('\n')
		if len(text) > 0 {
			line++
			if head > 0 && line > head {
				return nil
			}
			selected := start == 0 || line >= start && line <= end
			if selected {
				if lineNumbers {
					if _, writeErr := fmt.Fprintf(cmd.OutOrStdout(), "%6d\t", line); writeErr != nil {
						return writeErr
					}
				}
				if _, writeErr := io.WriteString(cmd.OutOrStdout(), text); writeErr != nil {
					return writeErr
				}
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("Read file line: %w", err)
		}
	}
}

func writeTail(cmd *cobra.Command, file io.Reader, count int, lineNumbers bool) error {
	reader := bufio.NewReader(file)
	capacity := count
	if capacity > 1024 {
		capacity = 1024
	}
	lines := make([]string, 0, capacity)
	lineNumber := 0
	for {
		text, err := reader.ReadString('\n')
		if len(text) > 0 {
			lineNumber++
			lines = append(lines, text)
			if len(lines) > count {
				lines = lines[1:]
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("Read file line: %w", err)
		}
	}
	firstLine := lineNumber - len(lines) + 1
	for i, line := range lines {
		if lineNumbers {
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%6d\t", firstLine+i); err != nil {
				return err
			}
		}
		if _, err := io.WriteString(cmd.OutOrStdout(), line); err != nil {
			return err
		}
	}
	return nil
}
