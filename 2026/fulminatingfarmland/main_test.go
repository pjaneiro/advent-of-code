package fulminatingfarmland_test

import (
	"testing"

	. "github.com/pjaneiro/advent-of-code/2026/fulminatingfarmland"
	"github.com/pjaneiro/advent-of-code/2026/internal/aoc/aoctest"
)

func TestChallenge1(t *testing.T) {
	aoctest.Run(t, "Challenge1", Challenge1, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"obbvb"}, Expected: 16, Error: false},
		{Name: "Example 2", Input: []string{"roygbv"}, Expected: 11, Error: false},
		{Name: "Example 3", Input: []string{"vbgyor"}, Expected: 30, Error: false},
		{Name: "Example 4", Input: []string{"vvvvvv"}, Expected: 35, Error: false},
	})
}

func TestChallenge2(t *testing.T) {
	aoctest.Run(t, "Challenge2", Challenge2, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"rybryb"}, Expected: 32, Error: false},
		{Name: "Example 2", Input: []string{"vrvbvg"}, Expected: 33, Error: false},
		{Name: "Example 3", Input: []string{"groovyyoyo"}, Expected: 55, Error: false},
		{Name: "Example 4", Input: []string{"roygbvroygbvroygbv"}, Expected: 103, Error: false},
	})
}
