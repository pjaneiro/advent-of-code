package main

import (
	"github.com/pjaneiro/advent-of-code/2017/corruptionchecksum"
	"github.com/pjaneiro/advent-of-code/2017/internal/aoc"
	"github.com/pjaneiro/advent-of-code/2017/inversecaptcha"
)

func main() {
	aoc.RunAll(
		inversecaptcha.Run,
		corruptionchecksum.Run,
	)
}
