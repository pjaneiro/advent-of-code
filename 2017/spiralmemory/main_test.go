package spiralmemory_test

import (
	"testing"

	"github.com/pjaneiro/advent-of-code/2017/internal/aoc/aoctest"
	. "github.com/pjaneiro/advent-of-code/2017/spiralmemory"
)

func TestChallenge1(t *testing.T) {
	aoctest.Run(t, "Challenge1", Challenge1, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"1"}, Expected: 0, Error: false},
		{Name: "Example 2", Input: []string{"12"}, Expected: 3, Error: false},
		{Name: "Example 3", Input: []string{"23"}, Expected: 2, Error: false},
		{Name: "Example 4", Input: []string{"1024"}, Expected: 31, Error: false},
	})
}

func TestChallenge2(t *testing.T) {
	aoctest.Run(t, "Challenge2", Challenge2, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"1"}, Expected: 1, Error: false},
		{Name: "Example 2", Input: []string{"4"}, Expected: 4, Error: false},
		{Name: "Example 3", Input: []string{"5"}, Expected: 5, Error: false},
		{Name: "Example 4", Input: []string{"806"}, Expected: 806, Error: false},
	})
}
