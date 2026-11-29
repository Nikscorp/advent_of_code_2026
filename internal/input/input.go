// Package input loads a day's personal puzzle input.
//
// Inputs are not committed (AoC asks not to redistribute them), so they are
// read at run time instead of being embedded: the repository still builds and
// the example tests still run in CI where input.txt does not exist.
package input

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Load returns input.txt from the directory of the calling source file
// (days/dayNN/), with trailing newlines trimmed. It panics if the file is
// missing: run `make new DAY=N` or `make input DAY=N` first.
func Load() string {
	_, file, _, ok := runtime.Caller(1)
	if !ok {
		panic("input: cannot locate caller")
	}
	s, err := read(filepath.Join(filepath.Dir(file), "input.txt"))
	if err != nil {
		panic(err)
	}
	return s
}

// LoadT is Load for tests: go test runs inside the package directory, and a
// missing or empty input.txt skips the test instead of failing it.
func LoadT(tb testing.TB) string {
	tb.Helper()
	s, err := read("input.txt")
	if err != nil {
		tb.Skipf("no personal input: %v", err)
	}
	return s
}

func read(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	s := strings.TrimRight(string(b), "\n")
	if s == "" {
		return "", &os.PathError{Op: "read", Path: path, Err: os.ErrNotExist}
	}
	return s, nil
}
