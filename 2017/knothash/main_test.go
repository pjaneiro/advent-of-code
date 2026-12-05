package knothash_test

import (
	"testing"

	"github.com/pjaneiro/advent-of-code/2017/internal/aoc/aoctest"
	. "github.com/pjaneiro/advent-of-code/2017/knothash"
)

func TestChallenge1(t *testing.T) {
	aoctest.Run(t, "Challenge1", Challenge1, []aoctest.TestCase[int]{
		// {Name: "Example 1", Input: []string{"3,4,1,5"}, Expected: 12, Error: false},
		{Name: "Example 1", Input: []string{"3,4,1,5"}, Expected: 2, Error: false},
	})
}

func TestChallenge2(t *testing.T) {
	aoctest.Run(t, "Challenge2", Challenge2, []aoctest.TestCase[string]{
		{Name: "Example 1", Input: []string{""}, Expected: "a2582a3a0e66e6e86e3812dcb672a272", Error: false},
		{Name: "Example 2", Input: []string{"AoC 2017"}, Expected: "33efeb34ea91902bb2f59c9920caa6cd", Error: false},
		{Name: "Example 3", Input: []string{"1,2,3"}, Expected: "3efbe78a8d82f29979031a4aa0b16a9d", Error: false},
		{Name: "Example 4", Input: []string{"1,2,4"}, Expected: "63960835bcdc130f0b66d7ff4f6a5a8e", Error: false},
	})
}
