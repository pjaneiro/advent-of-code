package main

import (
	"fmt"
	"time"

	"github.com/pjaneiro/advent-of-code/2017/corruptionchecksum"
	"github.com/pjaneiro/advent-of-code/2017/internal/aoc"
	"github.com/pjaneiro/advent-of-code/2017/inversecaptcha"
)

func main() {
	timerAll := time.Now()

	aoc.RunDay(inversecaptcha.Run)
	aoc.RunDay(corruptionchecksum.Run)

	fmt.Printf("Total time elapsed: %v\n", time.Since(timerAll))
}
