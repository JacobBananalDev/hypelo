package cli

import (
	"fmt"
	"io"
)

// Run executes the CLI and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if _, err := fmt.Fprintln(stdout, "Hello, Hypelo!"); err != nil {
		fmt.Fprintln(stderr, "hypelo:", err)
		return 1
	}
	return 0
}
