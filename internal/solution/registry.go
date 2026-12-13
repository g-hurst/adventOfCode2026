package solution

import (
	"fmt"
	"slices"
	"sync"
)

var (
	mu       sync.RWMutex
	registry = map[int]Solution{}
)

// Register adds a day's solution. It is meant to be called from a day package's init().
// It panics on an out-of-range or duplicate day: both are programmer errors that
// should surface at startup rather than silently dropping a day.
func Register(day int, s Solution) {
	if day < 1 || day > 12 {
		panic(fmt.Sprintf("solution: day %d out of range 1-12", day))
	}
	mu.Lock()
	defer mu.Unlock()
	if _, dup := registry[day]; dup {
		panic(fmt.Sprintf("solution: day %d registered twice", day))
	}
	registry[day] = s
}

// Get returns the solution for a day, if one is registered.
func Get(day int) (Solution, bool) {
	mu.RLock()
	defer mu.RUnlock()
	s, ok := registry[day]
	return s, ok
}

// Days returns the registered days in ascending order.
func Days() []int {
	mu.RLock()
	defer mu.RUnlock()
	days := make([]int, 0, len(registry))
	for d := range registry {
		days = append(days, d)
	}
	slices.Sort(days)
	return days
}
