---
name: aoc-review
description: Review the owner's Advent of Code 2026 solution after they solved it - correctness, edge cases, complexity, idiomatic Go 1.27, faster or more elegant approaches, and something new to learn. Use when the owner says "review day N", "code review", "можно лучше?", "сделай ревью", "how would you solve it", or asks for an optimised or alternative version of a solved day.
---

# Review a solved day

## Gate

Run `make status`: it refreshes `.aoc/stars.json` from the leaderboard (at most every 15 minutes)
and is the source of truth. Do not judge by `puzzle.md` or a stale `stars.json` alone: `puzzle.md`
is downloaded before solving and shows neither part 2 nor "Your puzzle answer was" until
`make puzzle DAY=N` re-downloads it. If `status` warns that it cannot read the leaderboard, report
that warning and ask the owner instead of assuming the day is unsolved. If neither part is solved,
use `aoc-hint` instead.

Once the stars say solved, run `make puzzle DAY=N` if `puzzle.md` lacks the solved part(s).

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
   recursion). Suggest one concrete experiment. Do not put a number on its effect ("2-3x faster")
   unless you measured it; an unmeasured guess is a hypothesis and must be worded as one.
5. **Learn something.** One idea, algorithm or library function worth remembering from this day,
   with a link (Wikipedia, Go docs, a well-known write-up).

## Output

A short list per section, each item with `file:line`. Mark severity: **bug**, **perf**, **style**, **idea**.
Do not rewrite the file unless the owner asks. When asked for an alternative implementation of a
**solved** part:

- Put it in a new file `days/dayNN/alt.go` (`part1Alt`, and `part2Alt` only if part 2 is solved).
  Add `TestPart1Alt` (same cases as `TestPart1`) and `BenchmarkPart1Alt`.
- Compare with `go test ./days/dayNN -run '^$' -bench 'Part1' -benchmem -count 3`, which writes
  nothing. `make bench` records only `BenchmarkPartN` into `bench.json` and the day README, so it is
  for the owner's solution, not for comparisons.
- Benchmark before showing the code. If the alternative is slower, say so with the numbers and why
  (a profile: `-cpuprofile`), and fix the obvious cause, e.g. map lookups inside a sort comparator.
- It is a demo: once the owner has read it, ask whether to delete `alt.go` and its tests/benchmarks
  rather than leaving them in the day.

## Second opinion

If another agent is available (for example Codex in the other pane via the `mailbox-chat` skill), ask it
for an independent review of the same files *without* sharing your findings first, telling it which
parts are solved, then merge: report where you disagree.
