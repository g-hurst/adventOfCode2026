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
