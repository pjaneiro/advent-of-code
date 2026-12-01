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
