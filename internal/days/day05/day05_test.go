package day05

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hurstg02/adventOfCode2026/internal/input"
)

const (
	wantPart1 = "4268"
	wantPart2 = "35332647"
)

func TestExample(t *testing.T) {
	in, err := input.Read(5, true)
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

// Every single-button example from the puzzle text. `from` is the screen
// before the press, `want` the screen after.
func TestButtons(t *testing.T) {
	tests := []struct {
		label      string
		button     Button
		from, want int
	}{
		{"[3]", Button{Op: OpAppend, A: 3}, 0, 3},
		{"[3]", Button{Op: OpAppend, A: 3}, 3, 33},
		{"[*11]", Button{Op: OpMul, A: 11}, 0, 0},
		{"[*11]", Button{Op: OpMul, A: 11}, 123, 1353},
		{"[/7]", Button{Op: OpDiv, A: 7}, 118, 16},
		{"[/7]", Button{Op: OpDiv, A: 7}, 16, 2},
		{"[1->8]", Button{Op: OpReplace, A: 1, B: 8}, 101, 808},
		{"[0->8]", Button{Op: OpReplace, A: 0, B: 8}, 0, 8},
		{"[oct]", Button{Op: OpOct}, 123, 173},
		{"[oct]", Button{Op: OpOct}, 173, 255},
		{"[bksp]", Button{Op: OpBksp}, 26, 2},
		{"[bksp]", Button{Op: OpBksp}, 2, 0},
		{"[bksp]", Button{Op: OpBksp}, 0, 0},
		// From the example list: [9][*9][1->9] reaches 89.
		{"[1->9]", Button{Op: OpReplace, A: 1, B: 9}, 81, 89},
		{"[/2]", Button{Op: OpDiv, A: 2}, 9, 4},
	}
	for _, tt := range tests {
		t.Run(tt.label, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.button.Press(tt.from), "%s pressed on %d", tt.label, tt.from)
		})
	}
}

func TestParseButton(t *testing.T) {
	tests := []struct {
		label string
		want  Button
	}{
		{"[9]", Button{Op: OpAppend, A: 9}},
		{"[*9]", Button{Op: OpMul, A: 9}},
		{"[/2]", Button{Op: OpDiv, A: 2}},
		{"[1->9]", Button{Op: OpReplace, A: 1, B: 9}},
		{"[0->8]", Button{Op: OpReplace, A: 0, B: 8}},
		{"[oct]", Button{Op: OpOct}},
		{"[bksp]", Button{Op: OpBksp}},
		{"[*11]", Button{Op: OpMul, A: 11}},
	}
	for _, tt := range tests {
		t.Run(tt.label, func(t *testing.T) {
			got, err := parseButton(tt.label)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

// The safety examples from part 2: a press that would show more than four
// digits does nothing.
func TestMaxDigits(t *testing.T) {
	double := Button{Op: OpMul, A: 2}.WithMaxDigits(4)
	assert.Equal(t, 8192, double.Press(4096), "4096 fits after [*2]")
	assert.Equal(t, 8192, double.Press(8192), "16384 has five digits, so [*2] does nothing")

	appendNine := Button{Op: OpAppend, A: 9}.WithMaxDigits(4)
	assert.Equal(t, 9999, appendNine.Press(999))
	assert.Equal(t, 9999, appendNine.Press(9999))

	unlimited := Button{Op: OpMul, A: 2}
	assert.Equal(t, 16384, unlimited.Press(8192), "no MaxDigits means no limit")
}
