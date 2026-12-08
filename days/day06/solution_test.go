package main

import (
	"testing"

	"github.com/Nikscorp/advent_of_code_2026/internal/input"
)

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
	// No example case: the puzzle's example uses other anchors and asks for light 7, not 2026.
	check(t, part2, []testCase{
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
