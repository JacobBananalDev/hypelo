package cli_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/JacobBananalDev/hypelo/internal/cli"
)

func TestPrintHello(t *testing.T) {
	var buf bytes.Buffer
	if err := cli.PrintHello(&buf); err != nil {
		t.Fatalf("PrintHello: %v", err)
	}
	got := buf.String()
	want := "Hello, Hypelo!\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

type failingWriter struct {
	err error
}

func (w failingWriter) Write([]byte) (int, error) {
	return 0, w.err
}

func TestPrintHelloWriteError(t *testing.T) {
	want := errors.New("write failed")
	if err := cli.PrintHello(failingWriter{err: want}); !errors.Is(err, want) {
		t.Errorf("got error %v, want %v", err, want)
	}
}
