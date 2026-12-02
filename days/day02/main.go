// Day 2: Fulminating Farmland
// https://adventofcode.com/2026/day/2
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Nikscorp/advent_of_code_2026/internal/input"
)

func main() {
	part := flag.Int("part", 0, "part to run: 1, 2 or 0 for both")
	answerFile := flag.String("answer-file", "", "write the answer of -part here (used by make submit)")
	flag.Parse()
	if *part < 0 || *part > 2 || (*answerFile != "" && *part == 0) {
		fmt.Fprintln(os.Stderr, "-part must be 1 or 2 (or 0 for both, without -answer-file)")
		os.Exit(2)
	}

	in := input.Load()
	for p, solve := range []func(string) any{part1, part2} {
		if *part != 0 && *part != p+1 {
			continue
		}
		start := time.Now()
		ans := solve(in)
		fmt.Printf("part %d: %v\t(%s)\n", p+1, ans, time.Since(start).Round(time.Microsecond))
		if *answerFile != "" {
			if err := os.WriteFile(*answerFile, fmt.Appendf(nil, "%v", ans), 0o600); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
	}
}
