package main

import (
	"fmt"
	"time"

	"github.com/pjaneiro/advent-of-code/2026/dustyshed"
)

func main() {
	timerAll := time.Now()
	timer := time.Now()

	timer = time.Now()
	dustyshed.Run()
	fmt.Printf("Time elapsed: %v\n\n", time.Since(timer))

	fmt.Printf("Total time elapsed: %v\n", time.Since(timerAll))
}
