package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/iamchitta07/ctree/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if cmd.IsUsageError(err) || isCobraUsageError(err) {
			os.Exit(2)
		}
		os.Exit(1)
	}
}

func isCobraUsageError(err error) bool {
	if err == nil {
		return false
	}
	message := err.Error()
	return strings.Contains(message, "Unknown command") || strings.Contains(message, "Unknown flag") ||
		strings.Contains(message, "Unknown shorthand flag")
}
