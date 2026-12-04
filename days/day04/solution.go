package main

import (
	"strings"
)

func part1(input string) any {
	res := 0
	for line := range strings.SplitSeq(input, "\n") {
		for k := 1; k <= len(line); k++ {
			if matches(line, k) {
				res += k
				break
			}
		}
	}

	return res
}

func part2(input string) any {
	line := strings.ReplaceAll(input, "\n", "")
	res := 0
	for k := 1; k <= len(line); k++ {
		if matches(line, k) {
			res += k
			break
		}
	}

	return res
}

func matches(line string, k int) bool {
	acc := []byte(line[:k])

	for i := k; i < len(line); i++ {
		pos := i % k
		if line[i] == acc[pos] {
			continue
		}

		if acc[pos] == '?' {
			acc[pos] = line[i]
			continue
		}

		if line[i] == '?' {
			continue
		}

		return false
	}

	return true
}
