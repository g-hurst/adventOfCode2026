package day06

import (
	"errors"
	"fmt"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hurstg02/adventOfCode2026/internal/input"
)

const (
	wantPart1 = "6"
	wantPart2 = "" // example uses different anchor lights; see TestPart2Example
)

func TestExample(t *testing.T) {
	in, err := input.Read(6, true)
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("no example for this day")
	}
	require.NoError(t, err)

	tests := []struct {
		name string
		fn   func(string) (string, error)
		want string
	}{
		{"part1", Solution{}.Part1, wantPart1},
		{"part2", Solution{}.Part2, wantPart2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.want == "" {
				t.Skip("expected answer not filled in yet")
			}
			got, err := tt.fn(in)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseConnections(t *testing.T) {
	in := "7-8\n6-9,8\n1-4,6\n5-7,6,2\n9-2,4\n3-1\n8-3\n"
	got, err := parseConnections(in)
	require.NoError(t, err)
	assert.Equal(t, map[int]map[int]struct{}{
		7: set(8),
		6: set(9, 8),
		1: set(4, 6),
		5: set(7, 6, 2),
		9: set(2, 4),
		3: set(1),
		8: set(3),
	}, got)

	_, err = parseConnections("7:8")
	assert.Error(t, err)
}

func set(ids ...int) map[int]struct{} {
	s := make(map[int]struct{}, len(ids))
	for _, id := range ids {
		s[id] = struct{}{}
	}
	return s
}

// exampleLinks returns the example's connections made undirected.
func exampleLinks(t *testing.T) map[int]map[int]struct{} {
	t.Helper()
	links, err := parseConnections("7-8\n6-9,8\n1-4,6\n5-7,6,2\n9-2,4\n3-1\n8-3\n")
	require.NoError(t, err)
	for id, ns := range links {
		for n := range ns {
			addLink(links, n, id)
		}
	}
	return links
}

func TestBFS(t *testing.T) {
	// 4--9--2
	// 1--6--5
	// 3--8--7
	got := bfs(exampleLinks(t), 6)
	assert.Equal(t, map[int]int{
		6: 0,
		1: 1, 9: 1, 5: 1, 8: 1,
		4: 2, 2: 2, 3: 2, 7: 2,
	}, got)
}

func TestGridCoords(t *testing.T) {
	links := exampleLinks(t)
	got, err := gridCoords(links)
	require.NoError(t, err)

	// lowest corner (2) at (0,0), lowest adjacent corner (4) at (0,2)
	assert.Equal(t, map[int][2]int{
		2: {0, 0}, 9: {0, 1}, 4: {0, 2},
		5: {1, 0}, 6: {1, 1}, 1: {1, 2},
		7: {2, 0}, 8: {2, 1}, 3: {2, 2},
	}, got)

	// structural check: every wire joins two cells exactly one step apart
	for id, ns := range links {
		for n := range ns {
			a, b := got[id], got[n]
			dist := abs(a[0]-b[0]) + abs(a[1]-b[1])
			assert.Equal(t, 1, dist, "link %d-%d", id, n)
		}
	}
}

// TestPart2Example: anchoring lights 1, 2, 3 at the example's positions puts
// light 7 at 12,22.
//
//	grid (from gridCoords)    world
//	2  9  4                   7  5  2
//	5  6  1        ->         8  6  9
//	7  8  3                   3  1  4
//
// with 1=(11,20), 2=(10,22), 3=(12,20) the 3x3 block spans x 10..12, y 20..22.
func TestPart2Example(t *testing.T) {
	links := exampleLinks(t)
	known := [3][2]int{{11, 20}, {10, 22}, {12, 20}}

	got, err := locate(links, known, 7)
	require.NoError(t, err)
	assert.Equal(t, "12,22", got)

	// the anchors must land where we put them, and every light must land on a
	// distinct cell inside the 3x3 block
	for i, want := range []string{"11,20", "10,22", "12,20"} {
		got, err := locate(links, known, i+1)
		require.NoError(t, err)
		assert.Equal(t, want, got, "anchor light %d", i+1)
	}
	seen := map[string]int{}
	for id := 1; id <= 9; id++ {
		got, err := locate(links, known, id)
		require.NoError(t, err, "light %d", id)
		var x, y int
		_, err = fmt.Sscanf(got, "%d,%d", &x, &y)
		require.NoError(t, err, "light %d: %q", id, got)
		assert.True(t, x >= 10 && x <= 12 && y >= 20 && y <= 22, "light %d at %s is outside the block", id, got)
		if prev, dup := seen[got]; dup {
			t.Errorf("lights %d and %d both at %s", prev, id, got)
		}
		seen[got] = id
	}

	// an unknown light is an error, not 0,0
	_, err = locate(links, known, 42)
	assert.Error(t, err)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
