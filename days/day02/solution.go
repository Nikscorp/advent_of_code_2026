package main

var m = map[byte]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

func part1(program string) any {
	res := 0
	cur := 0

	for i := 0; i < len(program); i++ {
		next := m[program[i]]
		if next > cur {
			res += next - cur
		} else {
			res += len(m) - (cur - next)
		}
		cur = next
	}

	return res
}

func part2(program string) any {
	var freqs [6]int
	for i := 0; i < len(program); i++ {
		freqs[m[program[i]]]++
	}

	cur := 0
	res := 0

	for range len(program) {
		for d := 6; d >= 1; d-- {
			next := (cur + d) % 6
			if freqs[next] > 0 {
				freqs[next]--
				cur = next
				res += d
				break
			}
		}
	}

	return res
}
