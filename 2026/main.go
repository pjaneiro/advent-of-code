package main

import (
	"github.com/pjaneiro/advent-of-code/2026/dustyshed"
	"github.com/pjaneiro/advent-of-code/2026/foggyforest"
	"github.com/pjaneiro/advent-of-code/2026/fulminatingfarmland"
	"github.com/pjaneiro/advent-of-code/2026/internal/aoc"
	"github.com/pjaneiro/advent-of-code/2026/perilouspier"
)

func main() {
	aoc.RunAll(
		dustyshed.Run,
		fulminatingfarmland.Run,
		foggyforest.Run,
		perilouspier.Run,
	)
}
