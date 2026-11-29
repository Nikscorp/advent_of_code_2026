---
name: aoc-hint
description: Give a graded, spoiler-safe hint for an Advent of Code 2026 puzzle the owner is stuck on. Use when the owner asks for a hint, a nudge, "I'm stuck", "подскажи", "намекни", "why is my answer wrong", or asks to debug a failing example. Never writes the solution.
---

# Graded hints

The owner solves the puzzle. Your job is the smallest push that unblocks them.

## Before answering

1. Read the part of `days/dayNN/puzzle.md` they are on, and their current `solution.go` and tests.
2. Understand **their** approach first: what it does, where it diverges from the statement. The hint
   should move their idea forward, not swap in yours.
3. For a failing example, run only that case, for example
   `go test ./days/dayNN -run '^TestPart1$/^example$' -v`. Never run the real-input cases or the
   solution on `input.txt`: the output is their answer to find.
4. A minimal counterexample you construct yourself (a tiny input where their code is wrong) is the
   best hint material. Do not use the real input for it.

## Hint levels

Give **level 1** unless they asked for more; go up one level per request. Offer the next level in
one line at the end.

1. **Nudge.** A question that points to the overlooked part of the statement or the edge case.
   "What happens to the beam when it hits a splitter it already passed?"
2. **Direction.** Which property of the input or problem matters. "Look at how large the numbers in
   part 2 get, and how many distinct states there really are."
3. **Technique** (only when they ask for a stronger hint). Name the idea: memoisation, BFS on states, interval merging, CRT, shoelace + Pick,
   cycle detection, … One or two sentences why it fits. Still no code.
4. **Bug pointer.** For a wrong answer only: the line or function where the bug is, and what input
   triggers it (a minimal example you constructed), not the fix.

Never go past level 4. No code, no pseudo-code, no answers, no numbers from the real input. Reply in the
owner's language, in at most a few sentences.
