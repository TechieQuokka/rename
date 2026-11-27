// Command rename batch-renames files in a directory or zip by pattern.
package main

import (
	"os"

	"github.com/TechieQuokka/rename/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
