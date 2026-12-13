// Package parse holds input-parsing helpers shared by every day.
// A bug here looks like a puzzle bug, so it has its own tests.
package parse

import (
	"regexp"
	"strconv"
	"strings"
)

// Lines splits input into lines. An empty input yields no lines.
func Lines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}

var intRE = regexp.MustCompile(`-?\d+`)

// Ints returns every integer in s, in order, including negatives.
// Non-numeric text between them is ignored, so "x=3, y=-7" yields [3 -7].
func Ints(s string) []int {
	matches := intRE.FindAllString(s, -1)
	out := make([]int, 0, len(matches))
	for _, m := range matches {
		n, err := strconv.Atoi(m)
		if err != nil {
			panic("parse.Ints: " + err.Error()) // only reachable on overflow
		}
		out = append(out, n)
	}
	return out
}

// Blocks splits input on blank lines, for puzzles with sections separated by "\n\n".
func Blocks(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n\n")
}

// TODO(you): Grid — pick the representation every grid day will build on.
//
//   []string                 cheapest: g[y][x] is a byte, prints as-is, but immutable.
//   [][]byte                 mutable in place (simulations, marking visited), still dense.
//   map[image.Point]byte     sparse; out-of-bounds is just a missing key, neighbours are
//                            p.Add(dir); natural for flood fills and growing/infinite planes,
//                            but slower and loses row order when printing.
//
// func Grid(s string) ??? {
// }
