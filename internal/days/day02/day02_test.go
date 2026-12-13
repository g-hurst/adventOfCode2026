package day02

import (
	"testing"

	"github.com/hurstg02/adventOfCode2026/internal/input"
)

const (
	wantPart1 = "" // fill in once the example answer is known
	wantPart2 = ""
)

func TestExample(t *testing.T) {
	in, err := input.Read(2, true)
	if err != nil {
		t.Fatal(err)
	}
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
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
