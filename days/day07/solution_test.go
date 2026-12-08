package main

import (
	"testing"

	"github.com/Nikscorp/advent_of_code_2026/internal/input"
)

// Auto-extracted from the puzzle page (first code block): double-check it.
const example = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`

func TestPart1(t *testing.T) {
	check(t, part1, []testCase{
		{name: "example", input: example, want: "10185,13797"},
		{name: "real", real: true, want: "17193,13857"},
	})
}

func TestPart2(t *testing.T) {
	check(t, part2, []testCase{
		{name: "example", input: example, want: nil}, // the puzzle gives no part 2 example
		// Hand-made: X and B depend on each other, no single line resolves either.
		{name: "cycle", input: "C is at 0,0\nX is +1,+0 from B\nB is between X and C", want: "2,0"},
		// Hand-made: M has two definitions, every line keeps two unknowns.
		{
			name:  "two definitions",
			input: "A is at 0,0\nM is between A and P\nM is +4,+2 from P\nX is between M and P",
			want:  "-6,-3",
		},
		{name: "real", real: true, want: "10066,19624"}, // your accepted answer, as a regression test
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
