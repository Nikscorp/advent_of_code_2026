package main

import (
	"strconv"
	"strings"
)

type instruction struct {
	a, b int
	typ  instructionType
}

func (i instruction) process(cur int) int {
	switch i.typ {
	case instrucitonTypeAppend:
		return cur*10 + i.a
	case instrucitonTypeMultiply:
		return cur * i.a
	case instrucitonTypeDivide:
		return cur / i.a
	case instrucitonTypeReplace:
		s := strconv.Itoa(cur)
		resS := strings.ReplaceAll(s, strconv.Itoa(i.a), strconv.Itoa(i.b))
		res, _ := strconv.Atoi(resS)
		return res
	case instrucitonTypeRemove:
		return cur / 10
	case instrucitonTypeOct:
		res := 0
		place := 1

		for cur != 0 {
			rem := cur % 8
			res += rem * place
			cur /= 8
			place *= 10
		}

		return res
	}

	panic(i.typ)
}

type instructionType int

const (
	instructionTypeUnknown instructionType = iota
	instrucitonTypeAppend
	instrucitonTypeMultiply
	instrucitonTypeDivide
	instrucitonTypeReplace
	instrucitonTypeOct
	instrucitonTypeRemove
)

func parseInstruction(raw string) instruction {
	if raw[0] != '[' || raw[len(raw)-1] != ']' {
		panic(raw)
	}

	first := raw[1]

	switch {
	case '0' <= first && first <= '9' && raw[2] == ']':
		return instruction{
			typ: instrucitonTypeAppend,
			a:   int(first - '0'),
		}
	case first == '*':
		return instruction{
			typ: instrucitonTypeMultiply,
			a:   int(raw[2] - '0'),
		}
	case first == '/':
		return instruction{
			typ: instrucitonTypeDivide,
			a:   int(raw[2] - '0'),
		}
	case raw[2] == '-' && raw[3] == '>':
		return instruction{
			typ: instrucitonTypeReplace,
			a:   int(raw[1] - '0'),
			b:   int(raw[4] - '0'),
		}
	case raw == "[oct]":
		return instruction{
			typ: instrucitonTypeOct,
		}
	case raw == "[bksp]":
		return instruction{
			typ: instrucitonTypeRemove,
		}
	}

	panic(raw)
}

func dfs(memo map[int]int, cur int, program []instruction, n int) {
	if v, ok := memo[cur]; ok && v <= n {
		return
	}

	memo[cur] = n

	if n >= 3 {
		return
	}

	for _, instr := range program {
		newCur := instr.process(cur)
		dfs(memo, newCur, program, n+1)
	}
}

func dfs2(memo map[int]struct{}, cur int, program []instruction) {
	if _, ok := memo[cur]; ok {
		return
	}

	memo[cur] = struct{}{}

	for _, instr := range program {
		newCur := instr.process(cur)
		if newCur > 9999 {
			newCur = cur
		}
		dfs2(memo, newCur, program)
	}
}

func part1(input string) any {
	programRaw := strings.Split(strings.TrimSpace(input), " ")

	program := make([]instruction, 0, len(programRaw))
	for _, instructionRaw := range programRaw {
		program = append(program, parseInstruction(instructionRaw))
	}

	memo := make(map[int]int)
	dfs(memo, 0, program, 0)

	res := 0

	// fmt.Println(slices.Sorted(maps.Keys(memo)))
	for k := range memo {
		res += k
	}

	return res
}

func part2(input string) any {
	programRaw := strings.Split(strings.TrimSpace(input), " ")

	program := make([]instruction, 0, len(programRaw))
	for _, instructionRaw := range programRaw {
		program = append(program, parseInstruction(instructionRaw))
	}

	memo := make(map[int]struct{})
	dfs2(memo, 0, program)

	res := 0

	// fmt.Println(slices.Sorted(maps.Keys(memo)))
	for k := range memo {
		res += k
	}

	return res
}
