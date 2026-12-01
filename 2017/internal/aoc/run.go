package aoc

import (
	"fmt"
	"time"
)

func RunDay(day func()) {
	timer := time.Now()
	day()
	fmt.Printf("Time elapsed: %v\n\n", time.Since(timer))
}

func RunAll(days ...func()) {
	start := time.Now()

	for _, day := range days {
		RunDay(day)
	}

	fmt.Printf("Total time elapsed: %v\n", time.Since(start))
}
