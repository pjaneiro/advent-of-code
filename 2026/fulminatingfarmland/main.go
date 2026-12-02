package fulminatingfarmland

import (
	"strings"

	"github.com/pjaneiro/advent-of-code/2026/internal/aoc"
)

var colors []byte = []byte{'r', 'o', 'y', 'g', 'b', 'v'}
var distances map[byte]map[byte]int = getDistances()

func getDistances() map[byte]map[byte]int {
	var result map[byte]map[byte]int = make(map[byte]map[byte]int)
	for _, b := range colors {
		result[b] = make(map[byte]int)
	}
	for i := 0; i < len(colors); i++ {
		for j := 1; j <= len(colors); j++ {
			result[colors[i]][colors[(i+j)%len(colors)]] = j
		}
	}
	return result
}

func calculateTotalRouteDistance(route string) int {
	result := 0
	cur := colors[0]
	for i := 0; i < len(route); i++ {
		result += distances[cur][route[i]]
		cur = route[i]
	}
	return result
}

func colorFrequencies(route string) map[byte]int {
	var counts map[byte]int = make(map[byte]int)
	for i := range len(route) {
		counts[route[i]]++
	}
	return counts
}

func Challenge1(data []string) (int, error) {
	return calculateTotalRouteDistance(data[0]), nil
}

func Challenge2(data []string) (int, error) {
	var counts map[byte]int = colorFrequencies(data[0])

	// Reverse the colors, so each color is followed by the furthest one.
	newRoute := ""
	length := len(colors)
	for i := range colors {
		c := colors[(length-i)%length]
		newRoute += strings.Repeat(string(c), counts[c])
	}

	return calculateTotalRouteDistance(newRoute), nil
}

func Run() {
	aoc.Run(
		"Day 2 - Fulminating Farmland",
		"fulminatingfarmland/input.txt",
		Challenge1,
		Challenge2,
	)
}
