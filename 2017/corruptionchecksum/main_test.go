package corruptionchecksum_test

import (
	"testing"

	. "github.com/pjaneiro/advent-of-code/2017/corruptionchecksum"
	"github.com/pjaneiro/advent-of-code/2017/internal/aoc/aoctest"
)

func TestChallenge1(t *testing.T) {
	aoctest.Run(t, "Challenge1", Challenge1, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"5 1 9 5", "7 5 3", "2 4 6 8"}, Expected: 18, Error: false},
	})
}

func TestChallenge2(t *testing.T) {
	aoctest.Run(t, "Challenge2", Challenge2, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"5 9 2 8", "9 4 7 3", "3 8 6 5"}, Expected: 9, Error: false},
	})
}
