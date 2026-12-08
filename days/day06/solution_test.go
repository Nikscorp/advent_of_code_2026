package main

import (
	"testing"

	"github.com/Nikscorp/advent_of_code_2026/internal/input"
)

// Auto-extracted from the puzzle page (first code block): double-check it.
const example = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

func TestPart1(t *testing.T) {
	check(t, part1, []testCase{
		{name: "example", input: example, want: 6},
		{name: "real", real: true, want: 849}, // your accepted answer, as a regression test
	})
}

func TestPart2(t *testing.T) {
	check(t, part2, []testCase{
		// The example uses other anchors (1→11,20  2→10,22  3→12,20), where 7 lands at "12,22".
		// part2(input) knows only the real anchors: to test the example, pass the anchors in.
		{name: "example", input: example, want: nil},
		{name: "real", real: true, want: nil}, // your accepted answer, as a regression test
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
