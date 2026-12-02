package main

import (
	"fmt"
	"os"

	"github.com/iamchitta07/ctree/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
