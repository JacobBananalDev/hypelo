package cli

import (
	"fmt"
	"io"
)

// PrintHello writes the startup greeting to w.
func PrintHello(w io.Writer) error {
	_, err := fmt.Fprintln(w, "Hello, Hypelo!")
	return err
}
