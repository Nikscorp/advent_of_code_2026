// Command aoc is the repository's helper: it scaffolds a day, downloads the
// input and puzzle text, runs and tests solutions, submits answers, records
// benchmarks, keeps README.md in sync with your stars and collects the day's
// best r/adventofcode posts.
//
//	go run ./cmd/aoc <command> [flags]
//
// Run `go run ./cmd/aoc help` for the list of commands.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Nikscorp/advent_of_code_2026/internal/aoc"
)

type command struct {
	name, args, help string
	run              func(c *aoc.Client, day int, fs *flag.FlagSet) error
	setup            func(fs *flag.FlagSet)
	noDay            bool        // the command ignores -day
	upcoming         func() bool // after flag parsing: default to the next puzzle to unlock
}

var commands []command

func main() {
	commands = []command{
		{name: "new", args: "[-day N] [-wait]", help: "scaffold days/dayNN, download input.txt and puzzle.md", run: cmdNew, setup: setupNew, upcoming: func() bool { return *newWait }},
		{name: "input", args: "[-day N]", help: "download days/dayNN/input.txt (kept if it exists)", run: cmdInput},
		{name: "puzzle", args: "[-day N]", help: "refresh days/dayNN/puzzle.md (part 2 appears after part 1)", run: cmdPuzzle},
		{name: "run", args: "[-day N] [-part P]", help: "run a solution on input.txt", run: cmdRun, setup: setupPart},
		{name: "test", args: "[-day N]", help: "go test -v a day", run: cmdTest},
		{name: "submit", args: "[-day N] -part P [answer]", help: "submit an answer (default: the solution's output)", run: cmdSubmit, setup: setupPart},
		{name: "bench", args: "[-day N] [-part P]", help: "benchmark a day, store results in bench.json and the day README", run: cmdBench, setup: setupPart},
		{name: "readme", args: "[-offline]", help: "refresh stars, badges and the results table in README.md", run: cmdReadme, setup: setupReadme, noDay: true},
		{name: "reddit", args: "[-day N] [-limit K]", help: "top r/adventofcode posts and memes for a day (needs Reddit API access)", run: cmdReddit, setup: setupReddit},
		{name: "status", args: "[-offline]", help: "refresh stars (max every 15 min), show unlock times and progress", run: cmdStatus, setup: setupStatus, noDay: true},
	}

	if len(os.Args) < 2 || os.Args[1] == "help" || os.Args[1] == "-h" || os.Args[1] == "--help" {
		usage()
		return
	}
	name := os.Args[1]
	for _, cmd := range commands {
		if cmd.name != name {
			continue
		}
		if err := runCommand(cmd, os.Args[2:]); err != nil {
			if errors.Is(err, aoc.ErrNoSession) {
				fmt.Fprintln(os.Stderr, "hint: copy the `session` cookie from adventofcode.com into ~/.config/aoc/session")
			}
			fmt.Fprintf(os.Stderr, "aoc %s: %v\n", name, err)
			os.Exit(1)
		}
		return
	}
	fmt.Fprintf(os.Stderr, "aoc: unknown command %q\n\n", name)
	usage()
	os.Exit(2)
}

func runCommand(cmd command, args []string) error {
	fs := flag.NewFlagSet(cmd.name, flag.ExitOnError)
	dayFlag := fs.String("day", "", "day number 1..12 (default: today's puzzle during the event)")
	if cmd.setup != nil {
		cmd.setup(fs)
	}
	_ = fs.Parse(args)
	c, err := aoc.NewClient()
	if err != nil {
		return err
	}
	day := 0
	if !cmd.noDay {
		upcoming := cmd.upcoming != nil && cmd.upcoming()
		if day, err = resolveDay(*dayFlag, time.Now(), upcoming); err != nil {
			return err
		}
	}
	return cmd.run(c, day, fs)
}

// resolveDay parses -day as a decimal number ("08" is 8), or picks the
// puzzle released in the last 24 hours. With upcoming (`new -wait`) it picks
// a puzzle released in the last hour, else the one unlocking next.
func resolveDay(s string, now time.Time, upcoming bool) (int, error) {
	s = strings.TrimSpace(s)
	if s != "" {
		d, err := strconv.ParseUint(s, 10, 8)
		if err != nil || d < 1 || d > aoc.Days {
			return 0, fmt.Errorf("-day must be a number 1..%d, got %q", aoc.Days, s)
		}
		return int(d), nil
	}
	// With -wait, a puzzle released under an hour ago still wins: the owner
	// started a little late and does not want to wait a whole day.
	window := 24 * time.Hour
	if upcoming {
		window = time.Hour
	}
	for d := 1; d <= aoc.Days; d++ {
		if since := now.Sub(aoc.Unlock(d)); since >= 0 && since < window {
			return d, nil
		}
	}
	for d := 1; upcoming && d <= aoc.Days; d++ {
		if until := aoc.Unlock(d).Sub(now); until > 0 && until <= 24*time.Hour {
			return d, nil
		}
	}
	if upcoming {
		return 0, fmt.Errorf("no puzzle unlocks in the next 24h: pass DAY=N (1..%d)", aoc.Days)
	}
	return 0, fmt.Errorf("no puzzle unlocked in the last 24h: pass DAY=N (1..%d)", aoc.Days)
}

func usage() {
	fmt.Printf("aoc — Advent of Code %d helper\n\nUsage: go run ./cmd/aoc <command> [flags]\n\n", aoc.Year)
	for _, c := range commands {
		fmt.Printf("  %-7s %-26s %s\n", c.name, c.args, c.help)
	}
	fmt.Println(`
Environment:
  AOC_SESSION_OP   1Password reference to the session cookie (op read)
  AOC_SESSION      session cookie itself (or ~/.config/aoc/session)
  AOC_USER_ID      numeric user id, for star tracking via your private leaderboard
  AOC_USER_AGENT   User-Agent sent to adventofcode.com; put your contact in it
  REDDIT_CLIENT_ID, REDDIT_CLIENT_SECRET   approved Reddit API app, for "reddit"`)
}

func dayDir(c *aoc.Client, day int) string {
	return fmt.Sprintf("%s/days/day%02d", c.Root, day)
}
