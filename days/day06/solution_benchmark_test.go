package main

import (
	"testing"

	"github.com/Nikscorp/advent_of_code_2026/internal/input"
)

func BenchmarkPart1(b *testing.B) {
	in := input.LoadT(b)
	for b.Loop() {
		part1(in)
	}
}

func BenchmarkPart2(b *testing.B) {
	in := input.LoadT(b)
	for b.Loop() {
		part2(in)
	}
}
