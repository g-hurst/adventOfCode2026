package day05

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/hurstg02/adventOfCode2026/internal/solution"
)

type Solution struct{}

func init() { solution.Register(5, Solution{}) }

// Op is the kind of operation a Button performs.
type Op int

const (
	OpAppend  Op = iota // [A]
	OpMul               // [*A]
	OpDiv               // [/A]
	OpReplace           // [A->B]
	OpOct               // [oct]
	OpBksp              // [bksp]
)

type Button struct {
	Op        Op
	A, B      int
	MaxDigits int
}

func (b Button) WithMaxDigits(n int) Button {
	b.MaxDigits = n
	return b
}

func (b Button) Press(v int) int {
	w := b.apply(v)
	if !b.fits(w) {
		return v
	}
	return w
}
func (b Button) fits(v int) bool {
	return b.MaxDigits == 0 || len(strconv.Itoa(v)) <= b.MaxDigits
}
func (b Button) apply(v int) int {
	switch b.Op {
	case OpAppend:
		return b.appendDigits(v)
	case OpMul:
		return b.multiply(v)
	case OpDiv:
		return b.divide(v)
	case OpReplace:
		return b.replace(v)
	case OpOct:
		return b.oct(v)
	case OpBksp:
		return b.bksp(v)
	}
	panic("day05: unknown button op " + strconv.Itoa(int(b.Op)))
}
func (b Button) appendDigits(v int) int {
	if v == 0 {
		return b.A
	}
	return atoi(strconv.Itoa(v) + strconv.Itoa(b.A))
}
func (b Button) multiply(v int) int { return v * b.A }
func (b Button) divide(v int) int { return v / b.A }
func (b Button) replace(v int) int {
	return atoi(strings.ReplaceAll(strconv.Itoa(v), strconv.Itoa(b.A), strconv.Itoa(b.B)))
}
func (Button) oct(v int) int { return atoi(strconv.FormatInt(int64(v), 8)) }
func (Button) bksp(v int) int { return v / 10 }

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic("day05: " + err.Error())
	}
	return n
}

func parseButton(label string) (Button, error) {
	inner, ok := strings.CutPrefix(label, "[")
	if ok {
		inner, ok = strings.CutSuffix(inner, "]")
	}
	if !ok {
		return Button{}, fmt.Errorf("button %q: not wrapped in [ ]", label)
	}

	switch {
	case inner == "oct":
		return Button{Op: OpOct}, nil
	case inner == "bksp":
		return Button{Op: OpBksp}, nil
	case strings.Contains(inner, "->"):
		from, to, _ := strings.Cut(inner, "->")
		a, errA := strconv.Atoi(from)
		b, errB := strconv.Atoi(to)
		if err := errors.Join(errA, errB); err != nil {
			return Button{}, fmt.Errorf("button %q: %w", label, err)
		}
		return Button{Op: OpReplace, A: a, B: b}, nil
	}

	op, digits := OpAppend, inner
	if rest, ok := strings.CutPrefix(inner, "*"); ok {
		op, digits = OpMul, rest
	} else if rest, ok := strings.CutPrefix(inner, "/"); ok {
		op, digits = OpDiv, rest
	}
	a, err := strconv.Atoi(digits)
	if err != nil {
		return Button{}, fmt.Errorf("button %q: %w", label, err)
	}
	if op == OpDiv && a == 0 {
		return Button{}, fmt.Errorf("button %q: divides by zero", label)
	}
	return Button{Op: op, A: a}, nil
}

func (Solution) Part1(input string) (string, error) {
	labels := strings.Fields(input)
	buttons := make([]Button, 0, len(labels))
	for _, label := range labels {
		b, err := parseButton(label)
		if err != nil {
			return "", err
		}
		buttons = append(buttons, b)
	}

	seen := map[int]bool{0: true}
	unexplored := []int{0} 
	for range 3 {
		var nextUnexplored []int
		for _, v := range unexplored {
			for _, b := range buttons {
				w := b.Press(v)
				if !seen[w] {
					seen[w] = true
					nextUnexplored = append(nextUnexplored, w)
				}
			}
		}
		unexplored = nextUnexplored
	}

	sum := 0
	for v := range seen {
		sum += v
	}
	return strconv.Itoa(sum), nil
}

func (Solution) Part2(input string) (string, error) {
	labels := strings.Fields(input)
	buttons := make([]Button, 0, len(labels))
	for _, label := range labels {
		b, err := parseButton(label)
		if err != nil {
			return "", err
		}
		buttons = append(buttons, b.WithMaxDigits(4))
	}

	seen := map[int]bool{0: true}
	unexplored := []int{0} 
	for len(unexplored) > 0 {
		var nextUnexplored []int
		for _, v := range unexplored {
			for _, b := range buttons {
				w := b.Press(v)
				if !seen[w] {
					seen[w] = true
					nextUnexplored = append(nextUnexplored, w)
				}
			}
		}
		unexplored = nextUnexplored
	}

	sum := 0
	for v := range seen {
		sum += v
	}
	return strconv.Itoa(sum), nil
}
