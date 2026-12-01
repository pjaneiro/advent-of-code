package highentropypassphrases

import (
	"sort"
	"strings"

	"github.com/pjaneiro/advent-of-code/2017/internal/aoc"
)

func Challenge1(data []string) (int, error) {
	valid := len(data)
	for _, passphrase := range data {
		tokens := strings.Fields(passphrase)
		var counts map[string]struct{} = make(map[string]struct{})

		for _, token := range tokens {
			if _, ok := counts[token]; ok {
				valid--
				break
			}
			counts[token] = struct{}{}
		}
	}
	return valid, nil
}

func Challenge2(data []string) (int, error) {
	valid := len(data)
	for _, passphrase := range data {
		tokens := strings.Fields(passphrase)
		var counts map[string]struct{} = make(map[string]struct{})

		for _, token := range tokens {
			sorted := []rune(token)
			sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
			if _, ok := counts[string(sorted)]; ok {
				valid--
				break
			}
			counts[string(sorted)] = struct{}{}
		}
	}
	return valid, nil
}

func Run() {
	aoc.Run(
		"Day 4 - High-Entropy Passphrases",
		"highentropypassphrases/input.txt",
		Challenge1,
		Challenge2,
	)
}
