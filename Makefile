# Advent of Code 2026 — `make help` lists everything.
# DAY defaults to the puzzle released in the last 24h; PART=1|2 (0 = both).
# Local settings (git-ignored), e.g. AOC_SESSION_OP and AOC_USER_ID: see .env.local.example
-include .env.local
export

AOC  := go run ./cmd/aoc
DAYF  = $(if $(DAY),-day $(DAY))
PARTF = $(if $(PART),-part $(PART))

.DEFAULT_GOAL := help
.PHONY: help session new wait input puzzle run test test-all bench submit readme reddit status lint check

help: ## show this help
	@awk 'BEGIN{FS=":.*## "} /^[a-z-]+:.*## /{printf "  \033[33m%-9s\033[0m %s\n",$$1,$$2}' $(MAKEFILE_LIST)
	@echo "\n  DAY defaults to today's puzzle during the event (DAY=3 or DAY=03); PART=1|2"

session: ## save the AoC cookie from the clipboard to 1Password
	@scripts/save-session.sh

new: ## scaffold a day, download input and puzzle (make new DAY=3)
	@$(AOC) new $(DAYF)

wait: ## like new, but sleeps until the unlock
	@$(AOC) new -wait $(DAYF)

input: ## download input.txt if missing
	@$(AOC) input $(DAYF)

puzzle: ## refresh puzzle.md, e.g. to get part 2
	@$(AOC) puzzle $(DAYF)

run: ## run a solution on input.txt (make run PART=2)
	@$(AOC) run $(DAYF) $(PARTF)

test: ## run a day's tests
	@$(AOC) test $(DAYF)

test-all: ## run all tests
	@go test -count=1 ./...

bench: ## benchmark a day and record the result (PART optional)
	@$(AOC) bench $(DAYF) $(PARTF)

submit: ## submit the solution's answer (make submit PART=1)
	@$(AOC) submit $(DAYF) $(PARTF)

readme: ## refresh stars and the results table in README.md
	@$(AOC) readme

reddit: ## top r/adventofcode posts for a day (needs Reddit API access)
	@$(AOC) reddit $(DAYF)

status: ## stars (refreshed from the leaderboard), unlock times, progress
	@$(AOC) status

lint: ## golangci-lint (needs v2.13+ for Go 1.27)
	@golangci-lint run ./...

check: lint test-all ## lint + all tests
