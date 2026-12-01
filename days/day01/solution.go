package main

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

type item struct {
	id  int
	cnt int
}

func part1(input string) any {
	m := make(map[int]int)
	for line := range strings.SplitSeq(input, "\n") {
		n, _ := strconv.Atoi(line)
		m[n]++
	}

	freqs := make([]item, 0, len(m))
	for k, v := range m {
		freqs = append(freqs, item{k, v})
	}

	slices.SortFunc(freqs, func(a, b item) int {
		return cmp.Compare(b.cnt, a.cnt)
	})

	return freqs[0].id * freqs[1].id * freqs[2].id
}

func part2(input string) any {
	m := make(map[int]int)
	for line := range strings.SplitSeq(input, "\n") {
		n, _ := strconv.Atoi(line)
		m[n]++
	}

	freqs := make([]item, 0, len(m))
	for k, v := range m {
		freqs = append(freqs, item{k, v})
	}

	slices.SortFunc(freqs, func(a, b item) int {
		return cmp.Compare(a.cnt, b.cnt)
	})

	return freqs[0].id * freqs[1].id * freqs[2].id
}
