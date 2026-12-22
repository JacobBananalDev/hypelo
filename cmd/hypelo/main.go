package main

import (
	"fmt"
	"os"

	"github.com/JacobBananalDev/hypelo/internal/cli"
)

func main() {
	if err := cli.PrintHello(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "hypelo:", err)
		os.Exit(1)
	}
}
