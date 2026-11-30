package main

import (
	"fmt"
	"time"
)

func main() {
	timerAll := time.Now()
	// timer := time.Now()

	fmt.Printf("Total time elapsed: %v\n", time.Since(timerAll))
}
