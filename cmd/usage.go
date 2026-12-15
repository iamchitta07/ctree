package cmd

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
)

var errUsage = errors.New("Usage error")

func usageArgs(validate cobra.PositionalArgs) cobra.PositionalArgs {
	return func(command *cobra.Command, args []string) error {
		if err := validate(command, args); err != nil {
			return fmt.Errorf("%w: %v", errUsage, err)
		}
		return nil
	}
}

func IsUsageError(err error) bool {
	return errors.Is(err, errUsage)
}
