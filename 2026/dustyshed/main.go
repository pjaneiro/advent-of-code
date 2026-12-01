package dustyshed

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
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
	fmt.Println("Day 1 - Dusty Shed")
	path := "dustyshed/input.txt"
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
