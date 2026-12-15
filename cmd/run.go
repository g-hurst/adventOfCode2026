package cmd

import (
	"errors"
	"fmt"
	"io"
	"io/fs"

	"github.com/spf13/cobra"

	"github.com/hurstg02/adventOfCode2026/internal/input"
	"github.com/hurstg02/adventOfCode2026/internal/solution"
)

type runOpts struct {
	part      int
	example   bool
	inputPath string
	all       bool
}

func newRunCmd() *cobra.Command {
	var o runOpts
	c := &cobra.Command{
		Use:   "run [day]",
		Short: "Run a day's solution",
		Example: `  aoc run 5             both parts on the real input
  aoc run 5 -p 2 -e     part 2 on the example input
  aoc run 5 -i my.txt   both parts on a file from disk
  aoc run --all         every registered day`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if o.part < 0 || o.part > 2 {
				return fmt.Errorf("--part must be 1 or 2 (or 0 for both), got %d", o.part)
			}
			out := cmd.OutOrStdout()
			switch {
			case o.all && len(args) > 0:
				return errors.New("give a day or --all, not both")
			case o.all && o.inputPath != "":
				return errors.New("--input applies to one day, not --all")
			case o.all:
				return runAll(out, o)
			case len(args) == 0:
				return errors.New("give a day to run, or --all")
			}
			day, err := parseDay(args[0])
			if err != nil {
				return err
			}
			return runDay(out, day, o)
		},
	}
	f := c.Flags()
	f.IntVarP(&o.part, "part", "p", 0, "part to run: 1 or 2 (0 runs both)")
	f.BoolVarP(&o.example, "example", "e", false, "use the example input")
	f.StringVarP(&o.inputPath, "input", "i", "", "read input from this file instead")
	f.BoolVarP(&o.all, "all", "a", false, "run every registered day")
	return c
}

// runDay resolves the input (--input > --example > real) and runs the requested parts.
// A part returning ErrNotImplemented or ErrSkipped is reported but is not a failure.
func runDay(out io.Writer, day int, o runOpts) error {
	sol, ok := solution.Get(day)
	if !ok {
		return fmt.Errorf("day %d is not registered: run `aoc new %d`", day, day)
	}

	var in string
	var err error
	if o.inputPath != "" {
		in, err = input.ReadPath(o.inputPath)
	} else {
		in, err = input.Read(day, o.example)
		// Not every puzzle has an example, so a missing one is not a failure.
		if o.example && errors.Is(err, fs.ErrNotExist) {
			fmt.Fprintf(out, "Day %02d: no example, skipped\n", day)
			return nil
		}
	}
	if err != nil {
		return err
	}

	parts := []struct {
		n  int
		fn func(string) (string, error)
	}{{1, sol.Part1}, {2, sol.Part2}}
	for _, p := range parts {
		if o.part != 0 && o.part != p.n {
			continue
		}
		ans, err := p.fn(in)
		switch {
		case errors.Is(err, solution.ErrNotImplemented):
			fmt.Fprintf(out, "Day %02d part %d: not implemented\n", day, p.n)
		case errors.Is(err, solution.ErrSkipped):
			fmt.Fprintf(out, "Day %02d part %d: %v\n", day, p.n, err)
		case err != nil:
			return fmt.Errorf("day %d part %d: %w", day, p.n, err)
		default:
			fmt.Fprintf(out, "Day %02d part %d: %s\n", day, p.n, ans)
		}
	}
	return nil
}

// runAll runs every registered day in order. A failing day doesn't stop the rest;
// the failures are returned together so the exit code is still non-zero.
func runAll(out io.Writer, o runOpts) error {
	var errs []error
	for _, day := range solution.Days() {
		if err := runDay(out, day, o); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func init() { rootCmd.AddCommand(newRunCmd()) }
