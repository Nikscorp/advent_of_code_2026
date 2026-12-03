package main

import "strings"

type coord struct{ i, j int }

func part1(input string) any {
	grid := make([][]byte, 0)
	for line := range strings.SplitSeq(input, "\n") {
		grid = append(grid, []byte(line))
	}

	n := max(len(grid), len(grid[0]))
	isOutside := func(c coord) bool {
		return c.i < 0 || c.j < 0 || c.i >= len(grid) || c.j >= len(grid[0])
	}
	isTree := func(c coord) bool {
		return grid[c.i][c.j] == '#'
	}

	res := 0
	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[0]); j++ {
			a1 := coord{i, j}
			if !isTree(a1) {
				continue
			}

			for d := 1; d < n; d++ {
				a2 := coord{a1.i, a1.j + d}
				a3 := coord{a1.i + d, a1.j}
				a4 := coord{a1.i + d, a1.j + d}
				if isOutside(a2) || isOutside(a3) || isOutside(a4) {
					break
				}

				if isTree(a2) && isTree(a3) && isTree(a4) {
					res++
				}
			}
		}
	}

	return res
}

func part2(input string) any {
	grid := make([][]byte, 0)
	for line := range strings.SplitSeq(input, "\n") {
		grid = append(grid, []byte(line))
	}

	n := max(len(grid), len(grid[0]))
	isOutside := func(c coord) bool {
		return c.i < 0 || c.j < 0 || c.i >= len(grid) || c.j >= len(grid[0])
	}
	isTree := func(c coord) bool {
		return grid[c.i][c.j] == '#'
	}

	res := 0
	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[0]); j++ {
			a1 := coord{i, j}
			if !isTree(a1) {
				continue
			}

			for d1 := range n {
				for d2 := 1; d2 < n; d2++ {
					a2 := coord{a1.i + d1, a1.j + d2}
					a3 := coord{a2.i + d2, a2.j - d1} // (x,y) -> (y,-x) on rotating clockwise on 90 degrees
					a4 := coord{a3.i - d1, a3.j - d2}
					if isOutside(a2) || isOutside(a3) || isOutside(a4) {
						continue
					}

					if isTree(a2) && isTree(a3) && isTree(a4) {
						res++
					}

				}
			}
		}
	}

	return res
}
