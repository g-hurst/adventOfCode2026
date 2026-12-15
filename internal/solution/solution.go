// Package solution defines the contract every day implements.
package solution

import "errors"

// Solution solves both parts of one day's puzzle from the raw input text.
// Answers are strings so a day can return numbers, letter readouts, or anything else.
type Solution interface {
	Part1(input string) (string, error)
	Part2(input string) (string, error)
}

// ErrNotImplemented is returned by a part that has not been solved yet.
// The CLI reports it without treating it as a failure.
var ErrNotImplemented = errors.New("not implemented")

// ErrSkipped is returned (usually wrapped with a reason) by a part that cannot
// run on the input it was given, e.g. an example too small for the question.
// The CLI reports it with the reason without treating it as a failure.
var ErrSkipped = errors.New("skipped")
