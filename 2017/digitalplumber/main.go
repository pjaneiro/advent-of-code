package digitalplumber

import (
	"strings"

	"github.com/pjaneiro/advent-of-code/2017/internal/aoc"
)

func parseInput(data []string) map[string][]string {
	var result map[string][]string = make(map[string][]string)

	for _, line := range data {
		parts := strings.Split(line, " <-> ")
		id := parts[0]
		children := strings.Split(parts[1], ", ")
		result[id] = children
	}

	return result
}

func visitNeighbours(node string, pipes map[string][]string, found map[string]struct{}) {
	if _, ok := found[node]; ok {
		return
	}
	found[node] = struct{}{}
	for _, child := range pipes[node] {
		visitNeighbours(child, pipes, found)
	}
}

func Challenge1(data []string) (int, error) {
	pipes := parseInput(data)
	var found map[string]struct{} = make(map[string]struct{})

	visitNeighbours("0", pipes, found)

	return len(found), nil
}

func Challenge2(data []string) (int, error) {
	pipes := parseInput(data)
	var found map[string]struct{} = make(map[string]struct{})
	var groups int = 0

	for node := range pipes {
		if _, ok := found[node]; !ok {
			groups++
			visitNeighbours(node, pipes, found)
		}
	}

	return groups, nil
}

func Run() {
	aoc.Run(
		"Day 12 - Digital Plumber",
		"digitalplumber/input.txt",
		Challenge1,
		Challenge2,
	)
}
