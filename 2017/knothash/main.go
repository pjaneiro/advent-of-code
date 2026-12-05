package knothash

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/pjaneiro/advent-of-code/2017/internal/aoc"
)

const SIZE = 256

func parseInput1(data []string) ([]int, error) {
	parts := strings.Split(data[0], ",")
	var result []int = make([]int, 0)
	for _, part := range parts {
		temp, err := strconv.Atoi(part)
		if err != nil {
			return nil, err
		}
		result = append(result, temp)
	}
	return result, nil
}

func parseInput2(data []string) []int {
	var result []int = make([]int, 0)
	for _, char := range data[0] {
		result = append(result, int(char))
	}
	return result
}

func getStartingList() []int {
	var list []int = make([]int, SIZE)
	for i := 0; i < SIZE; i++ {
		list[i] = i
	}
	return list
}

func knotRound(list, lengths []int, cur, skip int) (int, int) {
	size := len(list)
	for _, length := range lengths {
		for i := 0; i < length/2; i++ {
			start, end := (cur+i)%size, (cur+length-i-1)%size
			list[start], list[end] = list[end], list[start]
		}
		cur = (cur + length + skip) % size
		skip++
	}
	return cur, skip
}

func Challenge1(data []string) (int, error) {
	lengths, err := parseInput1(data)
	if err != nil {
		return 0, err
	}
	list := getStartingList()

	knotRound(list, lengths, 0, 0)

	return list[0] * list[1], nil
}

func Challenge2(data []string) (string, error) {
	lengths := parseInput2(data)
	lengths = append(lengths, 17, 31, 73, 47, 23)

	list := getStartingList()

	cur, skip := 0, 0
	for round := 0; round < 64; round++ {
		cur, skip = knotRound(list, lengths, cur, skip)
	}

	result := ""

	blockSize := 16
	for i := 0; i < blockSize; i++ {
		section := list[blockSize*i : blockSize*(i+1)]
		checksum := section[0]
		for j := 1; j < blockSize; j++ {
			checksum ^= section[j]
		}
		hex := fmt.Sprintf("%02x", checksum)
		result += hex
	}

	return result, nil
}

func Run() {
	aoc.Run(
		"Day 10 - Knot Hash",
		"knothash/input.txt",
		Challenge1,
		Challenge2,
	)
}
