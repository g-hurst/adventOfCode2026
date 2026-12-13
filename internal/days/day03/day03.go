package day03

import (
	"strconv"

	"github.com/hurstg02/adventOfCode2026/internal/parse"
	"github.com/hurstg02/adventOfCode2026/internal/solution"
)

type Solution struct{}

func init() { solution.Register(3, Solution{}) }

func (Solution) Part1(input string) (string, error) {
	trees := parse.Coordinates(input, '#')

	// findSquares returns every square whose top-left corner is topLeft.
	// trees has already been advanced past topLeft, so in reading order the
	// trees to its right on the same row come first.
	findSquares := func(topLeft parse.Coordinate) []square {
		var found []square
		// Each tree to the right on the same row is a candidate top-right corner.
		for i := 0; i < len(trees) && trees[i].Y == topLeft.Y; i++ {
			topRight := &trees[i]
			side := topRight.X - topLeft.X
			bottomY := topLeft.Y + side
			candidate := square{topLeft: &topLeft, topRight: topRight}

			// Second pass: look for both bottom corners on row bottomY.
			for j := i + 1; j < len(trees); j++ {
				t := &trees[j]
				if t.Y < bottomY {
					continue
				}
				if t.Y > bottomY {
					break // no more trees on this row
				}
				switch t.X {
				case topLeft.X:
					candidate.bottomLeft = t
				case topRight.X:
					candidate.bottomRight = t
				}
			}

			if candidate.isSquare() {
				found = append(found, candidate)
			}
		}
		return found
	}

	squares := make([]square, 0)
	for range len(trees) {
		coordinate := trees[0]
		trees = trees[1:]
		squares = append(squares, findSquares(coordinate)...)
	}

	return strconv.Itoa(len(squares)), nil
}

func (Solution) Part2(input string) (string, error) {
	return "", solution.ErrNotImplemented
}

type square struct {
	topLeft     *parse.Coordinate
	topRight    *parse.Coordinate
	bottomLeft  *parse.Coordinate
	bottomRight *parse.Coordinate
}

func (s square) isSquare() bool {
	if s.topLeft == nil || s.topRight == nil || s.bottomLeft == nil || s.bottomRight == nil {
		return false
	}
	return s.topLeft.X == s.bottomLeft.X &&
		s.topRight.X == s.bottomRight.X &&
		s.topLeft.Y == s.topRight.Y &&
		s.bottomLeft.Y == s.bottomRight.Y &&
		s.topRight.X-s.topLeft.X == s.bottomLeft.Y-s.topLeft.Y // width == height
}
