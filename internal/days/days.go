// Package days imports every day package for its init() side effect, which registers
// it with the solution registry. `aoc new` appends to this import block.
package days

import (
	_ "github.com/hurstg02/adventOfCode2026/internal/days/day01"
	_ "github.com/hurstg02/adventOfCode2026/internal/days/day02"
	_ "github.com/hurstg02/adventOfCode2026/internal/days/day03"
	_ "github.com/hurstg02/adventOfCode2026/internal/days/day04"
	_ "github.com/hurstg02/adventOfCode2026/internal/days/day05"
	_ "github.com/hurstg02/adventOfCode2026/internal/days/day06"
)
