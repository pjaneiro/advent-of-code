package amazeoftwistytrampolinesallalike_test

import (
	"testing"

	. "github.com/pjaneiro/advent-of-code/2017/amazeoftwistytrampolinesallalike"
	"github.com/pjaneiro/advent-of-code/2017/internal/aoc/aoctest"
)

func TestChallenge1(t *testing.T) {
	aoctest.Run(t, "Challenge1", Challenge1, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"0", "3", "0", "1", "-3"}, Expected: 5, Error: false},
	})
}

func TestChallenge2(t *testing.T) {
	aoctest.Run(t, "Challenge2", Challenge2, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"0", "3", "0", "1", "-3"}, Expected: 10, Error: false},
	})
}
