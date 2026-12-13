package day01

import (
	"cmp"
	"maps"
	"slices"
	"strconv"

	"github.com/hurstg02/adventOfCode2026/internal/parse"
	"github.com/hurstg02/adventOfCode2026/internal/solution"
)

type Solution struct{}

func init() { solution.Register(1, Solution{}) }

func (Solution) Part1(input string) (string, error) {
	counts, err := makeCounts(input)
	if err != nil {
		return "", err
	}
	ids := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return cmp.Or(
			cmp.Compare(counts[b], counts[a]),
			cmp.Compare(a, b),
		)
	})

	return strconv.Itoa(ids[0] * ids[1] * ids[2]), nil
}

func (Solution) Part2(input string) (string, error) {
	counts, err := makeCounts(input)
	if err != nil {
		return "", err
	}
	ids := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return cmp.Or(
			cmp.Compare(counts[a], counts[b]),
			cmp.Compare(b, a),
		)
	})

	return strconv.Itoa(ids[0] * ids[1] * ids[2]), nil
}

func makeCounts(input string) (map[int]int, error) {
	var counts map[int]int = make(map[int]int)
	for _, line := range parse.Lines(input) {
		if num, err := strconv.Atoi(line); err == nil {
			counts[num]++
		} else {
			return nil, err
		}
	}
	return counts, nil
}
