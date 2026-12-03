package main

import (
	"testing"

	"github.com/Nikscorp/advent_of_code_2026/internal/input"
)

// Auto-extracted from the puzzle page (first code block): double-check it.
const example = `#...#
.....
.....
.....
#...#`

const example2 = `.#..#
.....
.....
.#..#
.....`

const example3 = `.....
.....
.##..
.##..
.....`

const example4 = `#.###
.##.#
##.##
.#.#.
.##.#`

const example5 = `#..#
.##.
.##.
#..#`

const example6 = `#...#
.....
..#.#
.....
#.#.#`

const example7 = `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`

const example8 = `.##..
.##.#
.....
#.##.
..##.`

const example9 = `#.#.#
.....
#.#.#
.....
#.#.#`

const example10 = `#####
#####
#####
#####
#####`

// Part 2 examples (rotated squares).
const example2p2 = `.#...
....#
.....
#....
...#.`

const example3p2 = `..#..
.....
#...#
.....
..#..`

const example4p2 = `....#..
.......
#......
.......
......#
.......
..#....`

const example5p2 = `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`

const example6p2 = `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`

const example7p2 = `#######
#######
#######
#######
#######
#######
#######`

func TestPart1(t *testing.T) {
	check(t, part1, []testCase{
		{name: "example", input: example, want: 1},
		{name: "example2", input: example2, want: 1},
		{name: "example3", input: example3, want: 1},
		{name: "example4", input: example4, want: 1},
		{name: "example5", input: example5, want: 2},
		{name: "example6", input: example6, want: 2},
		{name: "example7", input: example7, want: 2},
		{name: "example8", input: example8, want: 2},
		{name: "example9", input: example9, want: 5},
		{name: "example10", input: example10, want: 30},

		{name: "real", real: true, want: 347}, // your accepted answer, as a regression test
	})
}

func TestPart2(t *testing.T) {
	check(t, part2, []testCase{
		{name: "example", input: example, want: 1},
		{name: "example2", input: example2p2, want: 1},
		{name: "example3", input: example3p2, want: 1},
		{name: "example4", input: example4p2, want: 1},
		{name: "example5", input: example5p2, want: 6},
		{name: "example6", input: example6p2, want: 6},
		{name: "example7", input: example4, want: 5},
		{name: "example8", input: example7p2, want: 196},

		{name: "real", real: true, want: 1579}, // your accepted answer, as a regression test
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
