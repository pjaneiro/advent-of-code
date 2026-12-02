package inversecaptcha_test

import (
	"testing"

	"github.com/pjaneiro/advent-of-code/2017/internal/aoc/aoctest"
	. "github.com/pjaneiro/advent-of-code/2017/inversecaptcha"
)

func TestChallenge1(t *testing.T) {
	aoctest.Run(t, "Challenge1", Challenge1, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"1122"}, Expected: 3, Error: false},
		{Name: "Example 2", Input: []string{"1111"}, Expected: 4, Error: false},
		{Name: "Example 3", Input: []string{"1234"}, Expected: 0, Error: false},
		{Name: "Example 4", Input: []string{"91212129"}, Expected: 9, Error: false},
	})
}

func TestChallenge2(t *testing.T) {
	aoctest.Run(t, "Challenge2", Challenge2, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"1212"}, Expected: 6, Error: false},
		{Name: "Example 2", Input: []string{"1221"}, Expected: 0, Error: false},
		{Name: "Example 3", Input: []string{"123425"}, Expected: 4, Error: false},
		{Name: "Example 4", Input: []string{"123123"}, Expected: 12, Error: false},
		{Name: "Example 5", Input: []string{"12131415"}, Expected: 4, Error: false},
	})
}
