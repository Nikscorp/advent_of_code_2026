---
name: aoc-day
description: Prepare an Advent of Code 2026 day for solving - scaffold days/dayNN, download input and puzzle, move the puzzle's examples and expected example answers into solution_test.go. Use when the owner says "prepare day N", "set up today", "new day", "подготовь день", or after part 1 is accepted to pull in part 2. Never writes solving code.
---

# Prepare a day

1. Scaffold. Run `make new DAY=N` (or `make wait` shortly before 05:00 UTC). It never overwrites
   source files or an existing `input.txt`; `puzzle.md` is regenerated, a `TBD` title is filled in.
2. **Gate:** if it printed "not fully prepared", or `days/dayNN/puzzle.md` does not exist, report the
   reasons it printed (no session → README → Setup; locked → `make wait`) and stop. Do not guess the
   puzzle from the title or from the web.
3. Read `days/dayNN/puzzle.md`. The scaffolder put the **first** code block into `const example` and
   the last bold code value of part 1 into the example `want`. Check both against the text:
   - If the example the answer refers to is a different block, fix `example`.
   - If there are several examples with separate answers, add one test case per example
     (`example2`, …). Copy the examples verbatim from the puzzle.
   - Answers that are numbers stay untyped constants (`want: 143`); text answers are strings.
   - Delete the `// FIXME` comment of every case you checked or filled: a FIXME that outlives the
     check is noise the owner has to clean up later.
4. After part 1 is accepted (the owner says so, or `make status` shows ⭐ for the day; `puzzle.md`
   only shows "Your puzzle answer was" after it is re-downloaded): run `make puzzle DAY=N`, then fill
   the part 2 example `want` the same way, and put the accepted part 1 answer into the `real` case of
   `TestPart1` only if the owner asks.
5. Run `make test DAY=N`. Example tests are expected to **fail** before the owner solves them: that is
   the point. Report only: title, how many examples, what you put in the tests.

Do not touch `solution.go` beyond what the template created. Do not describe the solution approach.
Do not summarise the puzzle unless asked (the owner reads it themselves).
