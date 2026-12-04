package foggyforest

import (
	"github.com/pjaneiro/advent-of-code/2026/internal/aoc"
)

func Challenge1(data []string) (int, error) {
	result := 0
	for topY := 0; topY < len(data); topY++ {
		for topLeftX := 0; topLeftX < len(data[topY]); topLeftX++ {
			if data[topY][topLeftX] != '#' {
				continue
			}
			for topRightX := topLeftX + 1; topRightX < len(data[topY]); topRightX++ {
				if data[topY][topRightX] != '#' {
					continue
				}
				side := topRightX - topLeftX
				if topY+side < len(data) && data[topY+side][topLeftX] == '#' && data[topY+side][topRightX] == '#' {
					result++
				}
			}
		}
	}
	return result, nil
}

func Challenge2(data []string) (int, error) {
	result := 0
	for topLeftY := 0; topLeftY < len(data); topLeftY++ {
		for topLeftX := 0; topLeftX < len(data[topLeftY]); topLeftX++ {
			if data[topLeftY][topLeftX] != '#' {
				continue
			}
			for topRightY := topLeftY; topRightY < len(data); topRightY++ {
				for topRightX := topLeftX + 1; topRightX < len(data[topLeftY]); topRightX++ {
					if data[topRightY][topRightX] != '#' {
						continue
					}
					dY, dX := topRightY-topLeftY, topRightX-topLeftX
					bottomRightY, bottomRightX := topRightY+dX, topRightX-dY
					if bottomRightY >= len(data) || bottomRightX < 0 {
						continue
					}
					bottomLeftY, bottomLeftX := topLeftY+dX, topLeftX-dY
					if bottomLeftX < 0 {
						continue
					}
					if data[bottomRightY][bottomRightX] == '#' && data[bottomLeftY][bottomLeftX] == '#' {
						result++
					}
				}
			}
		}
	}
	return result, nil
}

func Run() {
	aoc.Run(
		"Day 3 - Foggy Forest",
		"foggyforest/input.txt",
		Challenge1,
		Challenge2,
	)
}
