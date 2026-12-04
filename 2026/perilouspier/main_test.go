package perilouspier_test

import (
	"testing"

	"github.com/pjaneiro/advent-of-code/2026/internal/aoc/aoctest"
	. "github.com/pjaneiro/advent-of-code/2026/perilouspier"
)

func TestChallenge1(t *testing.T) {
	aoctest.Run(t, "Challenge1", Challenge1, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"rgbrgbrgbr", "?rv", "o??v???y", "??bg?v??", "??b?????", "???"}, Expected: 16, Error: false},
	})
}

func TestChallenge2(t *testing.T) {
	aoctest.Run(t, "Challenge2", Challenge2, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"rro??", "?g", "?g???", "??r?????", "??g?", "??", "yy?v?o", "???v", "b?g??", "?y??v?or", "????r?o", "??", "?????", "?r??v?r"}, Expected: 16, Error: false},
	})
}
