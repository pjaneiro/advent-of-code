package streamprocessing_test

import (
	"testing"

	"github.com/pjaneiro/advent-of-code/2017/internal/aoc/aoctest"
	. "github.com/pjaneiro/advent-of-code/2017/streamprocessing"
)

func TestChallenge1(t *testing.T) {
	aoctest.Run(t, "Challenge1", Challenge1, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"{}"}, Expected: 1, Error: false},
		{Name: "Example 2", Input: []string{"{{{}}}"}, Expected: 6, Error: false},
		{Name: "Example 3", Input: []string{"{{},{}}"}, Expected: 5, Error: false},
		{Name: "Example 4", Input: []string{"{{{},{},{{}}}}"}, Expected: 16, Error: false},
		{Name: "Example 5", Input: []string{"{<a>,<a>,<a>,<a>}"}, Expected: 1, Error: false},
		{Name: "Example 6", Input: []string{"{{<ab>},{<ab>},{<ab>},{<ab>}}"}, Expected: 9, Error: false},
		{Name: "Example 7", Input: []string{"{{<!!>},{<!!>},{<!!>},{<!!>}}"}, Expected: 9, Error: false},
		{Name: "Example 8", Input: []string{"{{<a!>},{<a!>},{<a!>},{<ab>}}"}, Expected: 3, Error: false},
		{Name: "Example 9", Input: []string{"{<!!!>{}>}"}, Expected: 1, Error: false},
	})
}

func TestChallenge2(t *testing.T) {
	aoctest.Run(t, "Challenge2", Challenge2, []aoctest.TestCase[int]{
		{Name: "Example 1", Input: []string{"{<>}"}, Expected: 0, Error: false},
		{Name: "Example 2", Input: []string{"{<random characters>}"}, Expected: 17, Error: false},
		{Name: "Example 3", Input: []string{"{<<<<>}"}, Expected: 3, Error: false},
		{Name: "Example 4", Input: []string{"{<{!>}>}"}, Expected: 2, Error: false},
		{Name: "Example 5", Input: []string{"{<!!>}"}, Expected: 0, Error: false},
		{Name: "Example 6", Input: []string{"{<!!!>>}"}, Expected: 0, Error: false},
		{Name: "Example 7", Input: []string{"{<{o\"i!a,<{i<a>}"}, Expected: 10, Error: false},
	})
}
