package day03

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPart1Maps(t *testing.T) {
	for grid, want := range map[string]string{
		// one square each
		"#...#\n.....\n.....\n.....\n#...#": "1",
		".#..#\n.....\n.....\n.#..#\n.....": "1",
		".....\n.....\n.##..\n.##..\n.....": "1",
		"#.###\n.##.#\n##.##\n.#.#.\n.##.#": "1",
		// two squares each
		"#..#\n.##.\n.##.\n#..#":                                        "2",
		"#...#\n.....\n..#.#\n.....\n#.#.#":                             "2",
		"#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#": "2",
		".##..\n.##.#\n.....\n#.##.\n..##.":                             "2",
		// four small and one large
		"#.#.#\n.....\n#.#.#\n.....\n#.#.#": "5",
		// every cell a tree
		"#####\n#####\n#####\n#####\n#####": "30",
	} {
		got, err := Solution{}.Part1(grid)
		require.NoError(t, err)
		assert.Equal(t, want, got, "Part1(\n%s\n) = %s, want %s", grid, got, want)
	}
}

func TestPart2Maps(t *testing.T) {
	for grid, want := range map[string]string{
		// one square each
		"#...#\n.....\n.....\n.....\n#...#":                             "1",
		".#...\n....#\n.....\n#....\n...#.":                             "1",
		"..#..\n.....\n#...#\n.....\n..#..":                             "1",
		"....#..\n.......\n#......\n.......\n......#\n.......\n..#....": "1",
		// four small, one medium, one large
		"#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#": "6",
		"..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..": "6",
		// same map as part 1, which found only 1
		"#.###\n.##.#\n##.##\n.#.#.\n.##.#": "5",
		// every cell a tree
		"#######\n#######\n#######\n#######\n#######\n#######\n#######": "196",
	} {
		got, err := Solution{}.Part2(grid)
		require.NoError(t, err)
		assert.Equal(t, want, got, "Part2(\n%s\n) = %s, want %s", grid, got, want)
	}
}
