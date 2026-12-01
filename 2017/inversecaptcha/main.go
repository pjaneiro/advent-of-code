package inversecaptcha

import (
	"fmt"

	"github.com/pjaneiro/advent-of-code/2017/internal/aoc"
)

func parseInput(data []string) []int {
	var result []int = make([]int, len(data[0]))
	for i := range data[0] {
		result[i] = int(data[0][i]) - 48
	}
	return result
}

func Challenge1(data []string) (int, error) {
	result := 0
	captcha := parseInput(data)
	for i := range captcha {
		if captcha[i] == captcha[(i+1)%len(captcha)] {
			result += captcha[i]
		}
	}
	return result, nil
}

func Challenge2(data []string) (int, error) {
	result := 0
	captcha := parseInput(data)
	step := len(captcha) / 2
	for i := range captcha {
		if captcha[i] == captcha[(i+step)%len(captcha)] {
			result += captcha[i]
		}
	}
	return result, nil
}

func Run() {
	fmt.Println("Day 1 - Inverse Captcha")
	path := "inversecaptcha/input.txt"
	data, err := aoc.ReadLines(path)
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
