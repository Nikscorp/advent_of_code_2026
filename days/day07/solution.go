package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"gonum.org/v1/gonum/mat"
)

type locationType int

const (
	locationTypeExact locationType = iota
	locationTypeDelta
	locationTypeBetween
)

type coord struct{ i, j int }

type location struct {
	name       string
	typ        locationType
	a          coord
	refA, refB string
}

var (
	exactRe   = regexp.MustCompile(`^([A-Z]+) is at (-?\d+),(-?\d+)$`)
	deltaRe   = regexp.MustCompile(`^([A-Z]+) is ([+-]\d+),([+-]\d+) from ([A-Z]+)$`)
	betweenRe = regexp.MustCompile(`^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$`)
)

func parseLocation(raw string) location {
	if m := exactRe.FindStringSubmatch(raw); m != nil {
		return location{
			name: m[1],
			typ:  locationTypeExact,
			a:    coord{atoi(m[2]), atoi(m[3])},
		}
	}

	if m := deltaRe.FindStringSubmatch(raw); m != nil {
		return location{
			name: m[1],
			typ:  locationTypeDelta,
			a:    coord{atoi(m[2]), atoi(m[3])},
			refA: m[4],
		}
	}

	if m := betweenRe.FindStringSubmatch(raw); m != nil {
		return location{
			name: m[1],
			typ:  locationTypeBetween,
			refA: m[2],
			refB: m[3],
		}
	}

	panic("unexpected line: " + raw)
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}

	return n
}

func find(want string, m map[string]location) (coord, bool) {
	v, ok := m[want]
	if !ok {
		return coord{}, false
	}

	if v.typ == locationTypeExact {
		return v.a, true
	}

	if v.typ == locationTypeDelta {
		ref, ok := find(v.refA, m)
		if !ok {
			return coord{}, false
		}
		res := coord{ref.i + v.a.i, ref.j + v.a.j}
		m[want] = location{
			typ: locationTypeExact,
			a:   res,
		}

		return res, true
	}

	if v.typ == locationTypeBetween {
		refA, ok1 := find(v.refA, m)
		refB, ok2 := find(v.refB, m)
		if !ok1 || !ok2 {
			return coord{}, false
		}
		res := coord{(refA.i + refB.i) / 2, (refA.j + refB.j) / 2}
		m[want] = location{
			typ: locationTypeExact,
			a:   res,
		}

		return res, true
	}

	panic(want)
}

func part1(input string) any {
	m := make(map[string]location)
	for line := range strings.SplitSeq(input, "\n") {
		parsed := parseLocation(line)
		m[parsed.name] = parsed
	}

	res, ok := find("SHOVEL", m)
	if !ok {
		panic("oh no")
	}

	return fmt.Sprintf("%d,%d", res.i, res.j)
}

func part2(input string) any {
	var locs []location
	col := make(map[string]int)
	addName := func(name string) {
		if _, ok := col[name]; !ok && name != "" {
			col[name] = len(col)
		}
	}
	for line := range strings.SplitSeq(input, "\n") {
		l := parseLocation(line)
		locs = append(locs, l)
		addName(l.name)
		addName(l.refA)
		addName(l.refB)
	}

	a := mat.NewDense(len(locs), len(col), nil)
	b := mat.NewDense(len(locs), 2, nil)
	add := func(r int, name string, v float64) {
		a.Set(r, col[name], a.At(r, col[name])+v)
	}
	for r, l := range locs {
		switch l.typ {
		case locationTypeExact:
			add(r, l.name, 1)
			b.Set(r, 0, float64(l.a.i))
			b.Set(r, 1, float64(l.a.j))
		case locationTypeDelta:
			add(r, l.name, 1)
			add(r, l.refA, -1)
			b.Set(r, 0, float64(l.a.i))
			b.Set(r, 1, float64(l.a.j))
		case locationTypeBetween:
			add(r, l.name, 2)
			add(r, l.refA, -1)
			add(r, l.refB, -1)
		}
	}

	var x mat.Dense
	if err := x.Solve(a, b); err != nil {
		panic(err)
	}

	c, ok := col["X"]
	if !ok {
		panic("oh no")
	}

	return fmt.Sprintf("%d,%d", int(math.Round(x.At(c, 0))), int(math.Round(x.At(c, 1))))
}
