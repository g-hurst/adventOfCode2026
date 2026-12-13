package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/hurstg02/adventOfCode2026/internal/solution"
)

type stubDay struct{}

func (stubDay) Part1(string) (string, error) { return "", solution.ErrNotImplemented }
func (stubDay) Part2(string) (string, error) { return "", solution.ErrNotImplemented }

func TestRunAllContinuesPastFailures(t *testing.T) {
	// Days 24 and 25 have no input files, so both fail.
	solution.Register(24, stubDay{})
	solution.Register(25, stubDay{})

	var out bytes.Buffer
	err := runAll(&out, runOpts{})
	if err == nil {
		t.Fatal("want an error, got nil")
	}
	for _, want := range []string{"day 24", "day 25"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
	if !strings.Contains(out.String(), "Day 01") {
		t.Errorf("output %q is missing day 1", out.String())
	}
}
