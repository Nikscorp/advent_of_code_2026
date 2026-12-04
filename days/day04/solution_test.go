package main

import (
	"testing"

	"github.com/Nikscorp/advent_of_code_2026/internal/input"
)

const example = `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`

const example2 = `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`

func TestPart1(t *testing.T) {
	check(t, part1, []testCase{
		{name: "example", input: example, want: 16},
		{name: "rgbrgbrgbr", input: "rgbrgbrgbr", want: 3},
		{name: "?rv", input: "?rv", want: 2},
		{name: "o??v???y", input: "o??v???y", want: 5},
		{name: "??bg?v??", input: "??bg?v??", want: 4},
		{name: "??b?????", input: "??b?????", want: 1},
		{name: "???", input: "???", want: 1},
		{name: "rg", input: "rg", want: 2},
		{name: "r", input: "r", want: 1},

		{name: "real", real: true, want: 7934},
	})
}

func TestPart2(t *testing.T) {
	check(t, part2, []testCase{
		{name: "example2", input: example2, want: 16},
		{name: "example2 joined", input: "rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r", want: 16},
		{name: "real", real: true, want: 1684},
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
