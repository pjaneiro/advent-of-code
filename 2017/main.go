package main

import (
	"fmt"
	"time"

	"github.com/pjaneiro/advent-of-code/2017/corruptionchecksum"
	"github.com/pjaneiro/advent-of-code/2017/inversecaptcha"
)

func main() {
	timerAll := time.Now()
	timer := time.Now()

	timer = time.Now()
	inversecaptcha.Run()
	fmt.Printf("Time elapsed: %v\n\n", time.Since(timer))

	timer = time.Now()
	corruptionchecksum.Run()
	fmt.Printf("Time elapsed: %v\n\n", time.Since(timer))

	fmt.Printf("Total time elapsed: %v\n", time.Since(timerAll))
}
