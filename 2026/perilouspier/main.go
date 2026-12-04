package perilouspier

import (
	"strings"

	"github.com/pjaneiro/advent-of-code/2026/internal/aoc"
)

func findMinSubString(data string) int {
	for testLength := 1; testLength <= len(data); testLength++ {
		found := true
	TEST:
		for testI := 0; testI < testLength; testI++ {
			var candidate byte = '?'
			for comparingI := testI; comparingI < len(data); comparingI += testLength {
				if candidate == '?' && data[comparingI] != '?' {
					candidate = data[comparingI]
				}
				if data[comparingI] == '?' || data[comparingI] == candidate {
					continue
				}
				found = false
				break TEST
			}
		}
		if found {
			return testLength
		}
	}
	return len(data)
}

func Challenge1(data []string) (int, error) {
	result := 0
	for _, line := range data {
		result += findMinSubString(line)
	}
	return result, nil
}

func Challenge2(data []string) (int, error) {
	var line string = strings.Join(data, "")
	return findMinSubString(line), nil
}

func Run() {
	aoc.Run(
		"Day 4 - Perilous Pier",
		"perilouspier/input.txt",
		Challenge1,
		Challenge2,
	)
}
