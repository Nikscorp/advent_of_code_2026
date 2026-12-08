package main

import (
	"maps"
	"strconv"
	"strings"
)

func part1(input string) any {
	graph := make(map[string][]string)
	for line := range strings.SplitSeq(input, "\n") {
		id, neighsRaw, ok := strings.Cut(line, "-")
		if !ok {
			panic(line)
		}

		neighs := strings.Split(neighsRaw, ",")
		graph[id] = append(graph[id], neighs...)
		for _, neigh := range neighs {
			graph[neigh] = append(graph[neigh], id)
		}
	}

	borders := make(map[string]struct{})
	for id, neighs := range graph {
		if len(neighs) < 4 {
			borders[id] = struct{}{}
		}
	}

	for len(graph)-len(borders) > 1 {
		curBorders := maps.Clone(borders)
		for id := range curBorders {
			for _, neigh := range graph[id] {
				borders[neigh] = struct{}{}
			}
		}
	}

	if len(borders) == len(graph) {
		panic("oh no")
	}

	res := 0
	for id := range graph {
		if _, ok := borders[id]; !ok {
			var err error
			res, err = strconv.Atoi(id)
			if err != nil {
				panic(err)
			}
			break
		}
	}

	return res
}

func part2(input string) any {
	return nil
}
