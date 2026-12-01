package aoc

import (
	"fmt"
	"time"
)

// RunDay executes the exercises for a specific day and prints elapsed time.
func RunDay(day func()) {
	timer := time.Now()
	day()
	fmt.Printf("Time elapsed: %v\n\n", time.Since(timer))
}

// RunAll executes all daily exercises and prints total elapsed time.
func RunAll(days ...func()) {
	start := time.Now()

	for _, day := range days {
		RunDay(day)
	}

	fmt.Printf("Total time elapsed: %v\n", time.Since(start))
}
