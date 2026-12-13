// Package cmd implements the aoc command-line interface.
package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/spf13/cobra"

	_ "github.com/hurstg02/adventOfCode2026/internal/days" // registers every day
)

var rootCmd = &cobra.Command{
	Use:          "aoc",
	Short:        "Advent of Code 2026 solutions",
	SilenceUsage: true, // print usage for bad arguments, not for puzzle errors
}

// Execute runs the root command. Cobra prints the error; the caller only sets the exit code.
func Execute() error {
	return rootCmd.Execute()
}

// parseDay parses and range-checks a day argument.
func parseDay(arg string) (int, error) {
	day, err := strconv.Atoi(arg)
	if err != nil || day < 1 || day > 25 {
		return 0, fmt.Errorf("invalid day %q: want a number from 1 to 25", arg)
	}
	return day, nil
}

// repoRoot walks up from the working directory to the directory holding go.mod,
// so `new` and `fetch` write to the right place from any subdirectory.
func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("go.mod not found: run aoc from inside the repository")
		}
		dir = parent
	}
}
