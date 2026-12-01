package dustyshed

import (
	"slices"
	"strconv"

	"github.com/pjaneiro/advent-of-code/2026/internal/aoc"
)

func parseInput(data []string) ([]int, error) {
	var result []int = make([]int, 0)
	for _, l := range data {
		val, err := strconv.Atoi(l)
		if err != nil {
			return []int{}, err
		}
		result = append(result, val)
	}
	return result, nil
}

func countFrequencies(input []int) []int {
	var counts map[int]int = make(map[int]int)
	for _, v := range input {
		counts[v]++
	}
	var keys []int = make([]int, 0)
	for item := range counts {
		keys = append(keys, item)
	}
	slices.SortFunc(keys, func(a, b int) int {
		return counts[b] - counts[a]
	})
	return keys
}

func Challenge1(data []string) (int, error) {
	input, err := parseInput(data)
	if err != nil {
		return 0, err
	}
	sorted := countFrequencies(input)
	return sorted[0] * sorted[1] * sorted[2], nil
}

func Challenge2(data []string) (int, error) {
	input, err := parseInput(data)
	if err != nil {
		return 0, err
	}
	sorted := countFrequencies(input)
	return sorted[len(sorted)-1] * sorted[len(sorted)-2] * sorted[len(sorted)-3], nil
}

func Run() {
	aoc.Run(
		"Day 1 - Dusty Shed",
		"dustyshed/input.txt",
		Challenge1,
		Challenge2,
	)
}
