package rhythmicfactory_test

import (
	"testing"

	"github.com/pjaneiro/advent-of-code/2026/internal/aoc/aoctest"
	. "github.com/pjaneiro/advent-of-code/2026/rhythmicfactory"
)

func TestChallenge1(t *testing.T) {
	aoctest.Run(t, "Challenge1", Challenge1, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"[9] [*9] [/2] [1->9] [oct] [bksp]"}, Expected: 4268, Error: false},
	})
}

func TestChallenge2(t *testing.T) {
	aoctest.Run(t, "Challenge2", Challenge2, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"[9] [*9] [/2] [1->9] [oct] [bksp]"}, Expected: 35332647, Error: false},
	})
}
