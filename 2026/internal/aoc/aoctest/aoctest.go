// Package aoctest runs the table-driven tests that every day shares.
package aoctest

import (
	"testing"

	"github.com/pjaneiro/advent-of-code/2026/internal/aoc"
)

// TestCase is one example for a puzzle part.
type TestCase struct {
	Name     string
	Input    []string
	Expected int
	Error    bool
}

// Run checks fn against every case as a subtest.
func Run(t *testing.T, name string, fn aoc.Challenge, cases []TestCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			actual, err := fn(tc.Input)
			switch {
			case err != nil && !tc.Error:
				t.Errorf("%s(%v) threw '%v', want %v", name, tc.Input, err, tc.Expected)
			case err == nil && tc.Error:
				t.Errorf("%s(%v) = %v, want to throw", name, tc.Input, actual)
			case err == nil && actual != tc.Expected:
				t.Errorf("%s(%v) = %v, want %v", name, tc.Input, actual, tc.Expected)
			}
		})
	}
}
