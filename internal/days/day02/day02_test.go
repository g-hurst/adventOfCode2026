package day02

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPart1Programs(t *testing.T) {
	for program, want := range map[string]string{
		"roygbv": "11",
		"vbgyor": "30",
		"vvvvvv": "35",
	} {
		got, err := Solution{}.Part1(program)
		require.NoError(t, err)
		assert.Equal(t, want, got, "Part1(%q) = %s, want %s", program, got, want)
	}
}

func TestPart2Programs(t *testing.T) {
	for program, want := range map[string]string{
		"vrvbvg":             "33",
		"groovyyoyo":         "55",
		"roygbvroygbvroygbv": "103",
	} {
		got, err := Solution{}.Part2(program)
		require.NoError(t, err)
		assert.Equal(t, want, got, "Part2(%q) = %s, want %s", program, got, want)
	}
}
