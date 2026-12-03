package streamprocessing

import (
	"github.com/pjaneiro/advent-of-code/2017/internal/aoc"
)

func removeCancelers(data string) string {
	var result string = data
	for i := 0; i < len(result); i++ {
		if result[i] == '!' {
			result = result[:i] + result[i+2:]
			i--
		}
	}
	return result
}

func removeGarbage(data string) (string, int) {
	var result string = data
	var count int = 0
	for i := 0; i < len(result); i++ {
		if result[i] == '<' {
			for j := i + 1; j < len(result); j++ {
				if result[j] == '>' {
					count += j - i - 1
					result = result[:i] + result[j+1:]
					break
				}
			}
		}
	}
	return result, count
}

func calculatePoints(data string, depth int) int {
	result := 0
	opened, closed := 0, 0
	start, end := -1, -1
	for i := 1; i < len(data)-1; i++ {
		if data[i] == '{' {
			opened++
			if start == -1 {
				start = i
			}
		} else if data[i] == '}' {
			closed++
			end = i
			if opened == closed {
				result += calculatePoints(data[start:end+1], depth+1)
				opened, closed = 0, 0
				start, end = -1, -1
			}
		}
	}
	return result + depth
}

func Challenge1(data []string) (int, error) {
	unCanceled := removeCancelers(data[0])
	unGarbaged, _ := removeGarbage(unCanceled)

	result := calculatePoints(unGarbaged, 1)
	return result, nil
}

func Challenge2(data []string) (int, error) {
	unCanceled := removeCancelers(data[0])

	_, result := removeGarbage(unCanceled)

	return result, nil
}

func Run() {
	aoc.Run(
		"Day 9 - Stream Processing",
		"streamprocessing/input.txt",
		Challenge1,
		Challenge2,
	)
}
