package main

import (
	"bytes"
	"embed"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"
	"time"

	"github.com/Nikscorp/advent_of_code_2026/internal/aoc"
)

//go:embed templates/*.tmpl
var templatesFS embed.FS

var (
	newWait  *bool
	partFlag *int
)

func setupNew(fs *flag.FlagSet) {
	newWait = fs.Bool("wait", false, "sleep until the puzzle unlocks, then download")
}

func setupPart(fs *flag.FlagSet) {
	partFlag = fs.Int("part", 0, "part: 1 or 2 (0 = both, where allowed)")
}

func cmdNew(c *aoc.Client, day int, _ *flag.FlagSet) error {
	if *newWait {
		waitUnlock(day)
	}
	dir := dayDir(c, day)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	var p *aoc.Puzzle
	var missing []string
	if !c.HasSession() {
		missing = append(missing, "no session cookie (README → Setup)")
	} else if time.Now().Before(aoc.Unlock(day)) {
		missing = append(missing, "the puzzle is still locked (use -wait)")
	} else {
		var err error
		if p, err = fetchPuzzle(c, day, false); err != nil {
			missing = append(missing, "puzzle.md: "+err.Error())
		}
		if err := fetchInput(c, day); err != nil {
			missing = append(missing, "input.txt: "+err.Error())
		}
	}

	if err := scaffold(c, day, templateData(day, p)); err != nil {
		return err
	}
	if len(missing) > 0 {
		fmt.Printf("\n⚠️  Day %d scaffolded, but not fully prepared:\n", day)
		for _, m := range missing {
			fmt.Printf("   - %s\n", m)
		}
		fmt.Printf("   Re-run `make new DAY=%d` when fixed: existing files are kept.\n", day)
		return nil
	}
	fmt.Printf("\n🎄 Day %d is ready: %s\n   make test DAY=%d   make run DAY=%d   make submit DAY=%d PART=1\n",
		day, rel(c, dir), day, day, day)
	return nil
}

// scaffold creates the missing template files of a day, never overwriting.
func scaffold(c *aoc.Client, day int, data tmplData) error {
	dir := dayDir(c, day)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmpl := template.Must(template.ParseFS(templatesFS, "templates/*.tmpl"))
	for _, t := range tmpl.Templates() {
		dst := filepath.Join(dir, strings.TrimSuffix(t.Name(), ".tmpl"))
		var buf bytes.Buffer
		if err := t.Execute(&buf, data); err != nil {
			return fmt.Errorf("%s: %w", t.Name(), err)
		}
		out := buf.Bytes()
		if strings.HasSuffix(dst, ".go") {
			f, err := format.Source(out)
			if err != nil {
				return fmt.Errorf("generated %s is not valid Go: %w", filepath.Base(dst), err)
			}
			out = f
		}
		f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, os.ErrExist) {
			fmt.Printf("  keep   %s\n", rel(c, dst))
			continue
		}
		if err != nil {
			return err
		}
		_, werr := f.Write(out)
		if err := errors.Join(werr, f.Close()); err != nil {
			return err
		}
		fmt.Printf("  create %s\n", rel(c, dst))
	}
	return nil
}

func cmdInput(c *aoc.Client, day int, _ *flag.FlagSet) error { return fetchInput(c, day) }

func cmdPuzzle(c *aoc.Client, day int, _ *flag.FlagSet) error {
	p, err := fetchPuzzle(c, day, true)
	if err != nil {
		return err
	}
	fmt.Printf("%s: %d part(s), %d code block(s), %d accepted answer(s)\n",
		p.Title, len(p.Parts), len(p.Examples), len(p.Answers))
	return nil
}

func cmdRun(c *aoc.Client, day int, _ *flag.FlagSet) error {
	if err := scaffolded(c, day); err != nil {
		return err
	}
	return goCmd(c, "run", fmt.Sprintf("./days/day%02d", day), "-part", strconv.Itoa(*partFlag))
}

func cmdTest(c *aoc.Client, day int, _ *flag.FlagSet) error {
	if err := scaffolded(c, day); err != nil {
		return err
	}
	return goCmd(c, "test", "-count=1", "-v", fmt.Sprintf("./days/day%02d", day))
}

func scaffolded(c *aoc.Client, day int) error {
	if _, err := os.Stat(filepath.Join(dayDir(c, day), "solution.go")); err != nil {
		return fmt.Errorf("day %d is not scaffolded yet: make new DAY=%d", day, day)
	}
	return nil
}

func goCmd(c *aoc.Client, args ...string) error {
	cmd := exec.Command("go", args...)
	cmd.Dir = c.Root
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func cmdSubmit(c *aoc.Client, day int, fs *flag.FlagSet) error {
	part := *partFlag
	if part != 1 && part != 2 {
		return errors.New("pass PART=1 or PART=2")
	}
	answer := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if fs.NArg() > 0 && answer == "" {
		return errors.New("the answer given on the command line is blank")
	}
	if fs.NArg() == 0 {
		var err error
		if answer, err = solutionAnswer(c, day, part); err != nil {
			return err
		}
	}
	if answer == "<nil>" {
		return fmt.Errorf("part%d returned nil: nothing to submit", part)
	}
	fmt.Printf("Submitting day %d part %d: %s\n", day, part, answer)
	v, msg, err := c.Submit(day, part, answer)
	if err != nil {
		return err
	}
	switch v {
	case aoc.Correct:
		fmt.Printf("⭐ %s\n", msg)
		fmt.Printf("\nNext: put %s into the \"real\" case of TestPart%d", answer, part)
		if part == 1 {
			fmt.Printf(", then `make puzzle DAY=%d` for part 2", day)
		}
		fmt.Println(".")
		return nil
	case aoc.WrongLevel:
		return fmt.Errorf("part %d is already solved or not unlocked yet: %s", part, msg)
	default:
		return fmt.Errorf("%s: %s", v, msg)
	}
}

// solutionAnswer runs the day with -answer-file, so debug output on stdout
// can never end up as the submitted value.
func solutionAnswer(c *aoc.Client, day, part int) (string, error) {
	if err := scaffolded(c, day); err != nil {
		return "", err
	}
	f, err := os.CreateTemp("", "aoc-answer-*")
	if err != nil {
		return "", err
	}
	f.Close()
	defer os.Remove(f.Name())
	if err := goCmd(c, "run", fmt.Sprintf("./days/day%02d", day),
		"-part", strconv.Itoa(part), "-answer-file", f.Name()); err != nil {
		return "", fmt.Errorf("running solution: %w", err)
	}
	b, err := os.ReadFile(f.Name())
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

// fetchInput writes days/dayNN/input.txt unless a non-empty one exists.
func fetchInput(c *aoc.Client, day int) error {
	dst := filepath.Join(dayDir(c, day), "input.txt")
	if st, err := os.Stat(dst); err == nil && st.Size() > 0 {
		fmt.Printf("  keep   %s\n", rel(c, dst))
		return nil
	}
	b, err := c.Input(day)
	if err != nil {
		return err
	}
	if err := aoc.WriteFileAtomic(dst, b); err != nil {
		return err
	}
	fmt.Printf("  input  %s (%d lines, %d bytes)\n", rel(c, dst), bytes.Count(b, []byte("\n")), len(b))
	return nil
}

// fetchPuzzle writes days/dayNN/puzzle.md (always regenerated: it is a
// local, git-ignored copy of the page).
func fetchPuzzle(c *aoc.Client, day int, refresh bool) (*aoc.Puzzle, error) {
	page, err := c.PuzzlePage(day, refresh)
	if err != nil {
		return nil, err
	}
	p, err := aoc.ParsePuzzle(day, page)
	if err != nil {
		return nil, err
	}
	dst := filepath.Join(dayDir(c, day), "puzzle.md")
	if err := aoc.WriteFileAtomic(dst, []byte(p.Markdown())); err != nil {
		return nil, err
	}
	fmt.Printf("  puzzle %s (Day %d: %s, %d part(s))\n", rel(c, dst), day, p.Title, len(p.Parts))
	fillTitle(c, day, p.Title)
	return p, nil
}

// fillTitle replaces the "TBD" title of a day scaffolded before it unlocked.
func fillTitle(c *aoc.Client, day int, title string) {
	old := fmt.Sprintf("Day %d: TBD", day)
	for _, f := range []string{"README.md", "main.go"} {
		p := filepath.Join(dayDir(c, day), f)
		if b, err := os.ReadFile(p); err == nil && bytes.Contains(b, []byte(old)) {
			_ = aoc.WriteFileAtomic(p, bytes.ReplaceAll(b, []byte(old), []byte(fmt.Sprintf("Day %d: %s", day, title))))
		}
	}
}

type tmplData struct {
	Year, Day      int
	Title          string
	Example        string // a Go string literal
	ExampleGuessed bool
	Want1          string // a Go expression
}

func templateData(day int, p *aoc.Puzzle) tmplData {
	d := tmplData{Year: aoc.Year, Day: day, Title: "TBD", Example: "``", Want1: "nil"}
	if p == nil {
		return d
	}
	d.Title = p.Title
	if len(p.Examples) > 0 {
		d.Example = goLiteral(p.Examples[0])
		d.ExampleGuessed = true
	}
	if len(p.ExampleAnswers) > 0 && p.ExampleAnswers[0] != "" {
		d.Want1 = goAnswer(p.ExampleAnswers[0])
	}
	return d
}

// goAnswer renders an example answer as a Go expression: canonical decimal
// numbers become untyped ints, anything else (including "007") a string.
func goAnswer(a string) string {
	if n, err := strconv.ParseInt(a, 10, 64); err == nil && strconv.FormatInt(n, 10) == a {
		return a
	}
	return strconv.Quote(a)
}

func goLiteral(s string) string {
	if strings.Contains(s, "`") || strings.Contains(s, "\r") {
		return strconv.Quote(s)
	}
	return "`" + s + "`"
}

func waitUnlock(day int) {
	u := aoc.Unlock(day)
	for {
		left := time.Until(u)
		if left <= 0 {
			break
		}
		fmt.Printf("\r⏳ day %d unlocks in %s   ", day, left.Round(time.Second))
		time.Sleep(min(left, time.Second))
	}
	// A short grace period: the very first second is the busiest.
	time.Sleep(2 * time.Second)
	fmt.Println("\r🎄 unlocked!                         ")
}

func rel(c *aoc.Client, p string) string {
	if r, err := filepath.Rel(c.Root, p); err == nil {
		return r
	}
	return p
}
