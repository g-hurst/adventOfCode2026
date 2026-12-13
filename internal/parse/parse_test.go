package parse

import (
	"slices"
	"testing"
)

func TestLines(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"a", []string{"a"}},
		{"a\nb", []string{"a", "b"}},
		{"  a\n b", []string{"  a", " b"}}, // leading whitespace preserved
		{"a\r\nb", []string{"a", "b"}},
	}
	for _, tt := range tests {
		if got := Lines(tt.in); !slices.Equal(got, tt.want) {
			t.Errorf("Lines(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestInts(t *testing.T) {
	tests := []struct {
		in   string
		want []int
	}{
		{"", []int{}},
		{"no numbers", []int{}},
		{"1 2 3", []int{1, 2, 3}},
		{"x=3, y=-7", []int{3, -7}},
		{"10-20", []int{10, -20}}, // a hyphen is read as a sign; split ranges yourself
	}
	for _, tt := range tests {
		if got := Ints(tt.in); !slices.Equal(got, tt.want) {
			t.Errorf("Ints(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestBlocks(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"a\nb", []string{"a\nb"}},
		{"a\nb\n\nc", []string{"a\nb", "c"}},
		{"a\r\n\r\nb", []string{"a", "b"}},
	}
	for _, tt := range tests {
		if got := Blocks(tt.in); !slices.Equal(got, tt.want) {
			t.Errorf("Blocks(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestCoordinates(t *testing.T) {
	tests := []struct {
		in   string
		want []Coordinate
	}{
		{"", nil},
		{"..\n..", nil},
		{"#.\n.#", []Coordinate{{0, 0, '#'}, {1, 1, '#'}}},
		{".@#\r\n#..", []Coordinate{{2, 0, '#'}, {0, 1, '#'}}},
		{"é#", []Coordinate{{1, 0, '#'}}}, // X counts runes, not bytes
	}
	for _, tt := range tests {
		if got := Coordinates(tt.in, '#'); !slices.Equal(got, tt.want) {
			t.Errorf("Coordinates(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}
