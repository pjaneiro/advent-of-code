package main

import (
	"github.com/pjaneiro/advent-of-code/2017/amazeoftwistytrampolinesallalike"
	"github.com/pjaneiro/advent-of-code/2017/corruptionchecksum"
	"github.com/pjaneiro/advent-of-code/2017/digitalplumber"
	"github.com/pjaneiro/advent-of-code/2017/hexed"
	"github.com/pjaneiro/advent-of-code/2017/highentropypassphrases"
	"github.com/pjaneiro/advent-of-code/2017/iheardyoulikeregisters"
	"github.com/pjaneiro/advent-of-code/2017/internal/aoc"
	"github.com/pjaneiro/advent-of-code/2017/inversecaptcha"
	"github.com/pjaneiro/advent-of-code/2017/knothash"
	"github.com/pjaneiro/advent-of-code/2017/memoryreallocation"
	"github.com/pjaneiro/advent-of-code/2017/recursivecircus"
	"github.com/pjaneiro/advent-of-code/2017/spiralmemory"
	"github.com/pjaneiro/advent-of-code/2017/streamprocessing"
)

func main() {
	aoc.RunAll(
		inversecaptcha.Run,
		corruptionchecksum.Run,
		spiralmemory.Run,
		highentropypassphrases.Run,
		amazeoftwistytrampolinesallalike.Run,
		memoryreallocation.Run,
		recursivecircus.Run,
		iheardyoulikeregisters.Run,
		streamprocessing.Run,
		knothash.Run,
		hexed.Run,
		digitalplumber.Run,
	)
}
