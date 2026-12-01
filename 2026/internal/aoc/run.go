package aoc

import (
	"fmt"
	"time"
)

// Challenge solves one part of a day's puzzle from its input lines.
type Challenge func([]string) (int, error)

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

// Run executes both challenges for a single day, printing their output.
func Run(title, path string, challenge1, challenge2 Challenge) {
	fmt.Println(title)
	data, err := ReadLines(path)
	if err != nil {
		fmt.Printf("Failed with error '%v\n", err)
		return
	}

	var result int
	result, err = challenge1(data)
	if err != nil {
		fmt.Printf("Error running challenge 1: %v\n", err)
	} else {
		fmt.Printf("Challenge 1: %d\n", result)
	}

	result, err = challenge2(data)
	if err != nil {
		fmt.Printf("Error running challenge 2: %v\n", err)
	} else {
		fmt.Printf("Challenge 2: %d\n", result)
	}
}
