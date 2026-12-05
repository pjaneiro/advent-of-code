package hexed

import (
	"strings"

	"github.com/pjaneiro/advent-of-code/2017/internal/aoc"
)

type Coord struct {
	y, x int
}

func abs(val int) int {
	if val < 0 {
		return -val
	}
	return val
}

func move(pos Coord, step string) (Coord, int) {
	switch step {
	case "n":
		pos.y += 2
	case "s":
		pos.y -= 2
	case "nw":
		pos.x, pos.y = pos.x-1, pos.y+1
	case "ne":
		pos.x, pos.y = pos.x+1, pos.y+1
	case "sw":
		pos.x, pos.y = pos.x-1, pos.y-1
	case "se":
		pos.x, pos.y = pos.x+1, pos.y-1
	}

	distance := 0
	if abs(pos.x) > abs(pos.y) {
		distance = abs(pos.x)
	} else {
		distance = abs(pos.x) + (abs(pos.y)-abs(pos.x))/2
	}
	return pos, distance
}

func Challenge1(data []string) (int, error) {
	steps := strings.Split(data[0], ",")
	var pos Coord = Coord{0, 0}
	var distance int = 0

	for _, step := range steps {
		pos, distance = move(pos, step)
	}

	return distance, nil
}

func Challenge2(data []string) (int, error) {
	steps := strings.Split(data[0], ",")
	var pos Coord = Coord{0, 0}
	distance, maxDistance := 0, 0

	for _, step := range steps {
		pos, distance = move(pos, step)
		maxDistance = max(maxDistance, distance)
	}

	return maxDistance, nil
}

func Run() {
	aoc.Run(
		"Day 11 - Hex Ed",
		"hexed/input.txt",
		Challenge1,
		Challenge2,
	)
}
