package amazeoftwistytrampolinesallalike

import (
	"strconv"

	"github.com/pjaneiro/advent-of-code/2017/internal/aoc"
)

func parseInput(data []string) ([]int, error) {
	var result []int = make([]int, len(data))
	var err error
	for i, el := range data {
		result[i], err = strconv.Atoi(el)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

func Challenge1(data []string) (int, error) {
	offsets, err := parseInput(data)
	if err != nil {
		return 0, err
	}
	count := 0
	for i := 0; i >= 0 && i < len(offsets); {
		count++
		jump := offsets[i]
		offsets[i]++
		i += jump
	}
	return count, nil
}

func Challenge2(data []string) (int, error) {
	offsets, err := parseInput(data)
	if err != nil {
		return 0, err
	}
	count := 0
	for i := 0; i >= 0 && i < len(offsets); {
		count++
		jump := offsets[i]
		if jump >= 3 {
			offsets[i]--
		} else {
			offsets[i]++
		}
		i += jump
	}
	return count, nil
}

func Run() {
	aoc.Run(
		"Day 5 - A Maze of Twisty Trampolines, All Alike",
		"amazeoftwistytrampolinesallalike/input.txt",
		Challenge1,
		Challenge2,
	)
}
