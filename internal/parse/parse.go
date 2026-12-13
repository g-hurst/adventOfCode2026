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

// Coordinate is one cell of a text grid. X is the column and Y the row,
// both counted from 0 at the top left.
type Coordinate struct {
	X, Y int
	Rune rune
}

// Coordinates returns every cell of the grid that holds r, in reading order
// (top to bottom, then left to right).
func Coordinates(s string, r rune) []Coordinate {
	var out []Coordinate
	for y, line := range Lines(s) {
		for x, c := range []rune(line) {
			if c == r {
				out = append(out, Coordinate{X: x, Y: y, Rune: c})
			}
		}
	}
	return out
}
