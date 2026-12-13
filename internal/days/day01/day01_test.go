package day01

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hurstg02/adventOfCode2026/internal/input"
)

const (
	wantPart1 = "186276" // 57 (x6) * 43 (x5) * 76 (x4)
	wantPart2 = "193050" // 45, 78, and 55
)

func TestExample(t *testing.T) {
	in, err := input.Read(1, true)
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
