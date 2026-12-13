package day04

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hurstg02/adventOfCode2026/internal/input"
)

const (
	wantPart1 = "16"
	wantPart2 = "29"
)

func TestExample(t *testing.T) {
	in, err := input.Read(4, true)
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

// Part 2's example is a different document from the one in day04_example.txt,
// so it is tested here instead of in TestExample.
func TestPart2Example(t *testing.T) {
	const doc = "rro??\n?g\n?g???\n??r?????\n??g?\n??\nyy?v?o\n???v\nb?g??\n?y??v?or\n????r?o\n??\n?????\n?r??v?r"
	got, err := Solution{}.Part2(doc)
	require.NoError(t, err)
	assert.Equal(t, "16", got)
}
