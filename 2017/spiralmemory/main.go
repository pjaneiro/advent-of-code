package spiralmemory

import (
	"math"
	"strconv"

	"github.com/pjaneiro/advent-of-code/2017/internal/aoc"
)

type Point struct {
	y, x int
}

var directions []Point = []Point{
	{0, 1},
	{-1, 0},
	{0, -1},
	{1, 0},
}

func parseInput(data []string) (int, error) {
	val, err := strconv.Atoi(data[0])
	if err != nil {
		return 0, err
	}
	return val, nil
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func Challenge1(data []string) (int, error) {
	input, err := parseInput(data)
	if err != nil {
		return 0, err
	}
	if input == 1 {
		return 0, nil
	}
	side, square := 0, 0
	for i := 1; i <= input; i += 2 {
		if i*i >= input {
			side, square = i, i*i
			break
		}
	}
	corners := []int{square - 3*(side-1), square - 2*(side-1), square - side + 1, square}
	mids := []int{corners[0] - (side-1)/2, corners[1] - (side-1)/2, corners[2] - (side-1)/2, corners[3] - (side-1)/2}
	dist := math.MaxInt
	for _, v := range mids {
		if abs(v-input) < dist {
			dist = abs(v - input)
		}
	}
	return dist + (side-1)/2, nil
}

func Challenge2(data []string) (int, error) {
	input, err := parseInput(data)
	if err != nil {
		return 0, err
	}

	var squares map[Point]int = make(map[Point]int)
	var pos Point = Point{0, 0}
	squares[pos] = 1
	dirI := 0
	steps := 1

	for squares[pos] < input {
		for i := 0; i < 2; i++ {
			for j := 0; j < steps; j++ {
				pos.y += directions[dirI].y
				pos.x += directions[dirI].x

				sum := 0

				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						if !(dx == 0 && dy == 0) {
							sum += squares[Point{pos.y + dy, pos.x + dx}]
						}
					}
				}

				if sum >= input {
					return sum, nil
				}
				squares[pos] = sum
			}
			dirI = (dirI + 1) % 4
		}
		steps++
	}

	return squares[pos], nil
}

func Run() {
	aoc.Run(
		"Day 3 - Spiral Memory",
		"spiralmemory/input.txt",
		Challenge1,
		Challenge2,
	)
}
