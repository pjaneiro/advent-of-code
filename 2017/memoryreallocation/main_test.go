package memoryreallocation_test

import (
	"testing"

	"github.com/pjaneiro/advent-of-code/2017/internal/aoc/aoctest"
	. "github.com/pjaneiro/advent-of-code/2017/memoryreallocation"
)

func TestChallenge1(t *testing.T) {
	aoctest.Run(t, "Challenge1", Challenge1, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"0 2 7 0"}, Expected: 5, Error: false},
	})
}

func TestChallenge2(t *testing.T) {
	aoctest.Run(t, "Challenge2", Challenge2, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"0 2 7 0"}, Expected: 4, Error: false},
	})
}
