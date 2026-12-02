package memoryreallocation

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/pjaneiro/advent-of-code/2017/internal/aoc"
)

func parseInput(data []string) ([]int, error) {
	var result []int = make([]int, 0)

	tokens := strings.Fields(data[0])
	for _, t := range tokens {
		n, err := strconv.Atoi(t)
		if err != nil {
			return nil, err
		}
		result = append(result, n)
	}

	return result, nil
}

func findEqual(banks []int) ([]int, int) {
	var found map[string]struct{} = make(map[string]struct{})
	for {
		state := fmt.Sprint(banks)
		if _, ok := found[state]; ok {
			break
		} else {
			found[state] = struct{}{}
		}
		max, maxIndex := math.MinInt, 0
		for i, v := range banks {
			if v > max {
				max, maxIndex = v, i
			}
		}
		banks[maxIndex] = 0
		for i := 1; i <= max; i++ {
			banks[(maxIndex+i)%len(banks)]++
		}
	}
	return banks, len(found)
}

func Challenge1(data []string) (int, error) {
	banks, err := parseInput(data)
	if err != nil {
		return 0, err
	}

	_, result := findEqual(banks)

	return result, nil
}

func Challenge2(data []string) (int, error) {
	banks, err := parseInput(data)
	if err != nil {
		return 0, err
	}

	seen, _ := findEqual(banks)
	_, result := findEqual(seen)

	return result, nil
}

func Run() {
	aoc.Run(
		"Day 6 - Memory Reallocation",
		"memoryreallocation/input.txt",
		Challenge1,
		Challenge2,
	)
}
