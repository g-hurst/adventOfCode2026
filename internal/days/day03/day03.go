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
	trees := parse.Coordinates(input, '#')

	// treeAt finds a tree by position in O(1), so each missing corner is one
	// lookup rather than a scan of every tree. Pointers into the original
	// backing array stay valid while trees is resliced below.
	treeAt := make(map[[2]int]*parse.Coordinate, len(trees))
	for i := range trees {
		treeAt[[2]int{trees[i].X, trees[i].Y}] = &trees[i]
	}

	// findSquares returns every square, at any rotation, whose top-left corner
	// is topLeft. trees has already been advanced past topLeft, so every tree
	// left in it comes later in reading order (same row to the right, or below).
	findSquares := func(topLeft parse.Coordinate) []square {
		var found []square
		// Every later tree is a candidate top-right corner.
		for i := range trees {
			candidate := square{topLeft: &topLeft, topRight: &trees[i]}

			// Turn the top edge 90° to reach the bottom corners. A nil from
			// the map means there's no tree there, and isSquare rejects it.
			dx, dy := candidate.edge()
			candidate.bottomLeft = treeAt[[2]int{topLeft.X - dy, topLeft.Y + dx}]
			candidate.bottomRight = treeAt[[2]int{candidate.topRight.X - dy, candidate.topRight.Y + dx}]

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

	// The top edge, topLeft -> topRight, sets both the size and the rotation.
	dx, dy := s.edge()
	// dx > 0 rules out a zero-size square, and with dy >= 0 it picks exactly one
	// of the four edges of any square, so each square is counted once.
	if dx <= 0 || dy < 0 {
		return false
	}

	// The side edges are the top edge turned 90° clockwise (in screen
	// coordinates, where Y grows downward): (dx, dy) -> (-dy, dx).
	return s.bottomLeft.X == s.topLeft.X-dy &&
		s.bottomLeft.Y == s.topLeft.Y+dx &&
		s.bottomRight.X == s.topRight.X-dy &&
		s.bottomRight.Y == s.topRight.Y+dx
}

// edge returns the vector from topLeft to topRight.
func (s square) edge() (dx, dy int) {
	return s.topRight.X - s.topLeft.X, s.topRight.Y - s.topLeft.Y
}
