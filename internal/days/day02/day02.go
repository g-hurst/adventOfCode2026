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
	// wheelBack finds the next color behind c that still has instructions left.
	// It returns c itself when none remain.
	wheelBack := func(c rune) (rune, int) {
		from := strings.IndexRune(colors, c)
		for steps := 1; steps < len(colors); steps++ {
			next := rune(colors[(from-steps+len(colors))%len(colors)])
			if colorTotals[next] > 0 {
				return next, len(colors) - steps
			}
		}
		return c, 0
	}

	total := 0
	color := 'r'
	for {
		total += colorTotals[color] * 6
		colorTotals[color] = 0
		nextColor, n := wheelBack(color)
		if nextColor == color {
			break
		}
		color = nextColor
		colorTotals[color]--
		total += n
	}

	return strconv.Itoa(total), nil
}
