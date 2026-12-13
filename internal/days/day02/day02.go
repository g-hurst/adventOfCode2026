package day02

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hurstg02/adventOfCode2026/internal/solution"
)

type Solution struct{}

func init() { solution.Register(2, Solution{}) }

// colors is the repeating waypoint pattern. The robot starts on the first one.
const colors = "roygbv"

func (Solution) Part1(input string) (string, error) {
	pos, total := 0, 0
	for i := range len(input) {
		target := strings.IndexByte(colors, input[i])
		if target < 0 {
			return "", fmt.Errorf("instruction %d: unknown color %q", i+1, input[i])
		}
		// Shift by one before and after the modulo to map a distance of 0 to 6.
		total += (target-pos+len(colors)-1)%len(colors) + 1
		pos = target
	}
	return strconv.Itoa(total), nil
}

func (Solution) Part2(input string) (string, error) {
	var colorTotals = make(map[rune]int)
	for _, c := range input {
		colorTotals[c]++
	}
	for _, c := range colors {
		fmt.Printf("%c: %d\n", c, colorTotals[c])
	}

	return "", solution.ErrNotImplemented
}
