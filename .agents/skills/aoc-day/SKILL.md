---
name: aoc-day
description: Prepare an Advent of Code 2026 day for solving - scaffold days/dayNN, download input and puzzle, move the puzzle's examples and expected example answers into solution_test.go. Use when the owner says "prepare day N", "set up today", "new day", "подготовь день", after part 1 is accepted to pull in part 2, or when committing a day ("commit day N", "закоммить день") - fills real-input tests with accepted answers, benchmarks, README, stars. Never writes solving code.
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
   `TestPart1`.
5. Run `make test DAY=N`. Example tests are expected to **fail** before the owner solves them: that is
   the point. Report only: title, how many examples, what you put in the tests.

# Committing a solved part

Whenever a day is committed (also "закоммить день N", half-solved days included), every accepted part
must leave the repo complete. Before `git commit`:

1. Run `make puzzle DAY=N` and read every "Your puzzle answer was `X`" in `puzzle.md`: it is the proof
   of an accepted part (the leaderboard behind `make status` lags up to 15 minutes, see below).
2. For each accepted part, the `real` case of `TestPartP` has `want:` the accepted answer (same type
   as the example wants: number or string). Unsolved parts keep `want: nil`.
3. `make test DAY=N`: all accepted parts pass, including `real`.
4. `make bench DAY=N PART=P` for each accepted part (both: `make bench DAY=N`). Never an unsolved part.
5. `make status`, then `make readme`. If `make status` still shows fewer stars than `puzzle.md` has
   accepted answers (leaderboard cache, at most one read per 15 minutes; never bypass it), set the
   day's count in `.aoc/stars.json` by hand to the number of accepted answers and run `make readme`
   again.
6. Commit the sources, tests, `bench.json`, the day README, the root `README.md` and `.aoc/stars.json`
   together, then push (see AGENTS.md → Git). Message `day N: <Title>`, `(part 1)` if half-solved.

Also check the other committed days while at it: a `real` case still at `nil` for an accepted part is
the most common leftover.

Do not touch `solution.go` beyond what the template created. Do not describe the solution approach.
Do not summarise the puzzle unless asked (the owner reads it themselves).
