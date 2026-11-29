---
name: aoc-review
description: Review the owner's Advent of Code 2026 solution after they solved it - correctness, edge cases, complexity, idiomatic Go 1.27, faster or more elegant approaches, and something new to learn. Use when the owner says "review day N", "code review", "можно лучше?", "сделай ревью", "how would you solve it", or asks for an optimised or alternative version of a solved day.
---

# Review a solved day

## Gate

Check the day is solved: `go run ./cmd/aoc status`, `.aoc/stars.json` has the day at 2, or
`days/dayNN/puzzle.md` has two "Your puzzle answer was" lines. If neither part is solved, use
`aoc-hint` instead.

**Only part 1 solved:** review `part1` only. Read only the part 1 section of `puzzle.md`, run only
`go test ./days/dayNN -run '^TestPart1$' -v` and `make bench DAY=N PART=1`, and say nothing about
part 2 (not even "this will come in handy later").

## Gather

- `days/dayNN/solution.go`, tests, `puzzle.md`, `bench.json` if present.
- The tests of the solved parts must pass. If `bench.json` lacks a solved part, run
  `make bench DAY=N PART=P` for each solved part (with the owner's OK: it updates the day README
  benchmark block). Never benchmark an unsolved part.
- Look at the real input's shape (`wc -l`, the number ranges, grid size) because complexity depends on it.
  Do not paste the input.

## Review, in this order

1. **Correctness.** Assumptions the code makes that the puzzle does not promise (input order,
   uniqueness, negative numbers, a trailing newline, ties). Name the input that would break it.
2. **Complexity.** Time and memory in terms of the input size, with the actual numbers.
   Is there an asymptotically better approach? Name it and why it applies.
3. **Go.** Idiomatic Go 1.27: `strings.Lines`/`SplitSeq`/`FieldsSeq`, `for range n`, `min`/`max`,
   `slices`, `maps`, iterators, `strconv` over `fmt.Sscanf` in hot loops, `[N]T` arrays as map keys,
   flat `[]byte` grids instead of `map[Point]`, preallocation. Repeated parsing between parts.
4. **Speed.** Only changes that a benchmark would show. Where the time goes (allocations, maps,
   recursion). Suggest one concrete experiment and the expected effect.
5. **Learn something.** One idea, algorithm or library function worth remembering from this day,
   with a link (Wikipedia, Go docs, a well-known write-up).

## Output

A short list per section, each item with `file:line`. Mark severity: **bug**, **perf**, **style**, **idea**.
Do not rewrite the file unless the owner asks. When asked for an alternative implementation of a
**solved** part, put it in a new file `days/dayNN/alt.go` (`part1Alt`, and `part2Alt` only if part 2 is
solved), add it to the tests and benchmarks, and compare with `make bench DAY=N PART=P`.

## Second opinion

If another agent is available (for example Codex in the other pane via the `mailbox-chat` skill), ask it
for an independent review of the same files *without* sharing your findings first, telling it which
parts are solved, then merge: report where you disagree.
