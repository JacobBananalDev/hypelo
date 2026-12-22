package cli_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/JacobBananalDev/hypelo/internal/cli"
)

func TestRun(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if got := cli.Run(nil, &stdout, &stderr); got != 0 {
		t.Errorf("exit code = %d, want 0", got)
	}
	got := stdout.String()
	want := "Hello, Hypelo!\n"
	if got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	if got := stderr.String(); got != "" {
		t.Errorf("stderr = %q, want empty", got)
	}
}

type failingWriter struct {
	err error
}

func (w failingWriter) Write([]byte) (int, error) {
	return 0, w.err
}

func TestRunWriteError(t *testing.T) {
	var stderr bytes.Buffer
	if got := cli.Run(nil, failingWriter{err: errors.New("write failed")}, &stderr); got != 1 {
		t.Errorf("exit code = %d, want 1", got)
	}
	if got, want := stderr.String(), "hypelo: write failed\n"; got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
}
