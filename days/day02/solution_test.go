package main

import (
	"testing"

	"github.com/Nikscorp/advent_of_code_2026/internal/input"
)

// Auto-extracted from the puzzle page (first code block): double-check it.
const example = `obbvb`

func TestPart1(t *testing.T) {
	check(t, part1, []testCase{
		{name: "example", input: example, want: 16},
		{name: "example2", input: `roygbv`, want: 11},
		{name: "example3", input: `vbgyor`, want: 30},
		{name: "example4", input: `vvvvvv`, want: 35},
		{name: "real", real: true, want: 3681}, // your accepted answer, as a regression test
	})
}

func TestPart2(t *testing.T) {
	check(t, part2, []testCase{
		{name: "example", input: `rybryb`, want: 32},
		{name: "example2", input: `vrvbvg`, want: 33},
		{name: "example3", input: `groovyyoyo`, want: 55},
		{name: "example4", input: `roygbvroygbvroygbv`, want: 103},
		{name: "real", real: true, want: 5935}, // your accepted answer, as a regression test
	})
}

// A real case runs on your personal input.txt and is skipped when it is
// missing (as in CI). A nil want skips the case until it is filled in.
type testCase struct {
	name  string
	input string
	real  bool
	want  any
}

func check(t *testing.T, solve func(string) any, tests []testCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.want == nil {
				t.Skip("want is not filled in yet")
			}
			in := tt.input
			if tt.real {
				in = input.LoadT(t)
			}
			if got := solve(in); got != tt.want {
				t.Errorf("got %v (%T), want %v (%T)", got, got, tt.want, tt.want)
			}
		})
	}
}
