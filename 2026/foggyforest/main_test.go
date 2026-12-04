package foggyforest_test

import (
	"testing"

	. "github.com/pjaneiro/advent-of-code/2026/foggyforest"
	"github.com/pjaneiro/advent-of-code/2026/internal/aoc/aoctest"
)

func TestChallenge1(t *testing.T) {
	aoctest.Run(t, "Challenge1", Challenge1, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"#.###", ".##.#", "##.##", ".#.#.", ".##.#"}, Expected: 1, Error: false},
		{Name: "Example 2", Input: []string{"#...#..", ".......", "..#...#", ".......", "#...#..", ".......", "..#...#"}, Expected: 2, Error: false},
		{Name: "Example 3", Input: []string{".##..", ".##.#", ".....", "#.##.", "..##."}, Expected: 2, Error: false},
		{Name: "Example 4", Input: []string{"#.#.#", ".....", "#.#.#", ".....", "#.#.#"}, Expected: 5, Error: false},
		{Name: "Example 5", Input: []string{"#####", "#####", "#####", "#####", "#####"}, Expected: 30, Error: false},
	})
}

func TestChallenge2(t *testing.T) {
	aoctest.Run(t, "Challenge2", Challenge2, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"..#..", ".....", "#...#", ".....", "..#.."}, Expected: 1, Error: false},
		{Name: "Example 2", Input: []string{"..#....", "....#..", ".#....#", "...#...", "#....#.", "..#....", "....#.."}, Expected: 6, Error: false},
		{Name: "Example 3", Input: []string{"#.###", ".##.#", "##.##", ".#.#.", ".##.#"}, Expected: 5, Error: false},
		{Name: "Example 4", Input: []string{"#######", "#######", "#######", "#######", "#######", "#######", "#######"}, Expected: 196, Error: false},
	})
}
