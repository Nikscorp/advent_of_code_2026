package main

import (
	"testing"

	"github.com/Nikscorp/advent_of_code_2026/internal/input"
)

// Auto-extracted from the puzzle page (first code block): double-check it.
const example = `[9] [*9] [/2] [1->9] [oct] [bksp]`

func TestPart1(t *testing.T) {
	check(t, part1, []testCase{
		{name: "example", input: example, want: 4268},
		{name: "real", real: true, want: 27045}, // your accepted answer, as a regression test
	})
}

func TestPart2(t *testing.T) {
	check(t, part2, []testCase{
		{name: "example", input: example, want: 35332647},
		{name: "real", real: true, want: 40365486}, // your accepted answer, as a regression test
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
