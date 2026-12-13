// Package input serves puzzle inputs embedded at compile time, so tests and the
// CLI find them regardless of the working directory.
package input

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// The pattern must match at least one file or the package will not compile,
// which is why day01's placeholder inputs are committed even when empty.
//
//go:embed data/*.txt
var data embed.FS

// Name returns the embedded file name for a day's input, e.g. day05.txt or day05_example.txt.
func Name(day int, example bool) string {
	if example {
		return fmt.Sprintf("day%02d_example.txt", day)
	}
	return fmt.Sprintf("day%02d.txt", day)
}

// Read returns a day's embedded input with exactly one trailing newline removed.
// The error for a missing file matches fs.ErrNotExist.
func Read(day int, example bool) (string, error) {
	name := Name(day, example)
	b, err := data.ReadFile("data/" + name)
	if errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("no input for day %d: add internal/input/data/%s: %w", day, name, fs.ErrNotExist)
	}
	if err != nil {
		return "", err
	}
	return trim(string(b)), nil
}

// Exists reports whether a day's embedded input file exists and is non-empty.
func Exists(day int, example bool) bool {
	b, err := data.ReadFile("data/" + Name(day, example))
	return err == nil && len(b) > 0
}

// ReadPath reads an input from disk, for the --input override.
func ReadPath(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return trim(string(b)), nil
}

// trim drops one trailing newline (and a preceding \r). It deliberately does not use
// strings.TrimSpace: leading whitespace is significant in grid puzzles.
func trim(s string) string {
	s = strings.TrimSuffix(s, "\n")
	return strings.TrimSuffix(s, "\r")
}
