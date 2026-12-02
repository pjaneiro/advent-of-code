package highentropypassphrases_test

import (
	"testing"

	. "github.com/pjaneiro/advent-of-code/2017/highentropypassphrases"
	"github.com/pjaneiro/advent-of-code/2017/internal/aoc/aoctest"
)

func TestChallenge1(t *testing.T) {
	aoctest.Run(t, "Challenge1", Challenge1, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"aa bb cc dd ee", "aa bb cc dd aa", "aa bb cc dd aaa"}, Expected: 2, Error: false},
	})
}

func TestChallenge2(t *testing.T) {
	aoctest.Run(t, "Challenge2", Challenge2, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"abcde fghij", "abcde xyz ecdab", "a ab abc abd abf abj", "iiii oiii ooii oooi oooo", "oiii ioii iioi iiio"}, Expected: 3, Error: false},
	})
}
