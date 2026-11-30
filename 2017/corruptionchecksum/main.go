package corruptionchecksum

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func readLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, nil
}

func Challenge1(data []string) (int, error) {
	result := 0
	for _, line := range data {
		min, max := math.MaxInt, math.MinInt
		tokens := strings.Fields(line)
		for _, item := range tokens {
			val, err := strconv.Atoi(item)
			if err != nil {
				return 0, err
			}
			if val < min {
				min = val
			}
			if val > max {
				max = val
			}
		}
		result += max - min
	}
	return result, nil
}

func Challenge2(data []string) (int, error) {
	result := 0
	for _, line := range data {
		tokens := strings.Fields(line)
		var lineNums []int = make([]int, len(tokens))
		var err error
		for i, item := range tokens {
			lineNums[i], err = strconv.Atoi(item)
			if err != nil {
				return 0, err
			}
		}
	INNER:
		for i := 0; i < len(lineNums); i++ {
			for j := i + 1; j < len(lineNums); j++ {
				if lineNums[i]%lineNums[j] == 0 {
					result += lineNums[i] / lineNums[j]
					break INNER
				}
				if lineNums[j]%lineNums[i] == 0 {
					result += lineNums[j] / lineNums[i]
					break INNER
				}
			}
		}
	}
	return result, nil
}

func Run() {
	fmt.Println("Day 2 - Corruption Checksum")
	path := "corruptionchecksum/input.txt"
	data, err := readLines(path)
	if err != nil {
		fmt.Printf("Failed with error '%v'\n", err)
	}

	var result int
	result, err = Challenge1(data)
	if err != nil {
		fmt.Printf("Error running challenge 1: %v\n", err)
	} else {
		fmt.Printf("Challenge 1: %d\n", result)
	}

	result, err = Challenge2(data)
	if err != nil {
		fmt.Printf("Error running challenge 2: %v\n", err)
	} else {
		fmt.Printf("Challenge 2: %d\n", result)
	}
}
