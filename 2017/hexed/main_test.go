package hexed_test

import (
	"testing"

	. "github.com/pjaneiro/advent-of-code/2017/hexed"
	"github.com/pjaneiro/advent-of-code/2017/internal/aoc/aoctest"
)

func TestChallenge1(t *testing.T) {
	aoctest.Run(t, "Challenge1", Challenge1, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"ne,ne,ne"}, Expected: 3, Error: false},
		{Name: "Example 2", Input: []string{"ne,ne,sw,sw"}, Expected: 0, Error: false},
		{Name: "Example 3", Input: []string{"ne,ne,s,s"}, Expected: 2, Error: false},
		{Name: "Example 4", Input: []string{"se,sw,se,sw,sw"}, Expected: 3, Error: false},
		{Name: "Example 5", Input: []string{"ne,se,ne,se"}, Expected: 4, Error: false},
	})
}

func TestChallenge2(t *testing.T) {
	aoctest.Run(t, "Challenge2", Challenge2, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"ne,ne,sw,sw"}, Expected: 2, Error: false},
	})
}
