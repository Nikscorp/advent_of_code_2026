package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/Nikscorp/advent_of_code_2026/internal/aoc"
)

var readmeOffline *bool

func setupReadme(fs *flag.FlagSet) {
	readmeOffline = fs.Bool("offline", false, "do not contact adventofcode.com, use stars.json and local submissions")
}

func cmdReadme(c *aoc.Client, _ int, _ *flag.FlagSet) error {
	p, err := c.LoadProgress()
	if err != nil {
		return err
	}
	if !*readmeOffline {
		if p, err = c.RefreshProgress(p); err != nil {
			fmt.Fprintf(os.Stderr, "warning: leaderboard: %v (using local data)\n", err)
		}
	}
	if err := c.SaveProgress(p); err != nil {
		return err
	}
	stars := p.Days

	path := filepath.Join(c.Root, "README.md")
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	s := string(b)
	s, err = replaceBlock(s, "badges", badges(c, stars))
	if err != nil {
		return err
	}
	s, err = replaceBlock(s, "table", table(c, stars))
	if err != nil {
		return err
	}
	if err := aoc.WriteFileAtomic(path, []byte(s)); err != nil {
		return err
	}
	fmt.Printf("README.md: %d⭐, %d/%d days complete\n", stars.Total(), stars.Completed(), aoc.Days)
	return nil
}

func replaceBlock(s, name, body string) (string, error) {
	start, end := "<!-- aoc:"+name+" -->", "<!-- /aoc:"+name+" -->"
	i, j := strings.Index(s, start), strings.Index(s, end)
	if i < 0 || j < i {
		return s, fmt.Errorf("README.md: markers %s … %s not found", start, end)
	}
	return s[:i+len(start)] + "\n" + body + s[j:], nil
}

func badge(label, message, color string) string {
	esc := func(s string) string {
		return strings.NewReplacer("-", "--", "_", "__", " ", "%20").Replace(url.PathEscape(s))
	}
	return fmt.Sprintf("![%s](https://img.shields.io/badge/%s-%s-%s?style=for-the-badge)", label, esc(label), esc(message), color)
}

func badges(c *aoc.Client, stars aoc.Stars) string {
	unlocked := 0
	for d := 1; d <= aoc.Days; d++ {
		if !time.Now().Before(aoc.Unlock(d)) {
			unlocked = d
		}
	}
	return strings.Join([]string{
		badge("stars ⭐", fmt.Sprintf("%d/%d", stars.Total(), 2*aoc.Days), "f5c518"),
		badge("days completed", fmt.Sprintf("%d/%d", stars.Completed(), aoc.Days), "009900"),
		badge("unlocked", fmt.Sprintf("%d/%d", unlocked, aoc.Days), "0f0f23"),
		badge("Go", strings.TrimPrefix(goVersion(c), "go"), "00add8"),
	}, " ") + "\n\n<code>" + progressBar(stars) + "</code>\n"
}

func goVersion(c *aoc.Client) string {
	b, err := os.ReadFile(filepath.Join(c.Root, "go.mod"))
	if err == nil {
		if m := regexp.MustCompile(`(?m)^go (\S+)`).FindSubmatch(b); m != nil {
			return string(m[1])
		}
	}
	return runtime.Version()
}

// progressBar renders one glyph per day: · none, ☆ one star, ★ both.
func progressBar(stars aoc.Stars) string {
	var b strings.Builder
	for d := 1; d <= aoc.Days; d++ {
		b.WriteString([]string{"·", "☆", "★"}[min(stars[d], 2)])
	}
	fmt.Fprintf(&b, " %d%%", 100*stars.Total()/(2*aoc.Days))
	return b.String()
}

func table(c *aoc.Client, stars aoc.Stars) string {
	var b strings.Builder
	b.WriteString("| Day | Puzzle | Part 1 | Part 2 | Solution | Time (part 1 / part 2) |\n")
	b.WriteString("| :-: | :----- | :----: | :----: | :------: | ---------------------: |\n")
	star := func(ok bool) string {
		if ok {
			return "⭐"
		}
		return " "
	}
	for d := 1; d <= aoc.Days; d++ {
		dir := fmt.Sprintf("days/day%02d", d)
		title := dayTitle(c, d)
		if title == "" && time.Now().Before(aoc.Unlock(d)) {
			fmt.Fprintf(&b, "| %d | 🔒 _%s_ | | | | |\n", d, aoc.Unlock(d).Format("Dec 2"))
			continue
		}
		if title == "" {
			title = "Day " + strconv.Itoa(d)
		}
		sol := " "
		if _, err := os.Stat(filepath.Join(c.Root, dir, "solution.go")); err == nil {
			sol = fmt.Sprintf("[Go](%s/solution.go) · [notes](%s/README.md)", dir, dir)
		}
		fmt.Fprintf(&b, "| %d | [%s](https://adventofcode.com/%d/day/%d) | %s | %s | %s | %s |\n",
			d, title, aoc.Year, d, star(stars[d] >= 1), star(stars[d] >= 2), sol, benchCell(c, d))
	}
	return b.String()
}

var dayTitleRe = regexp.MustCompile(`(?m)^# Day \d+: (.+)$`)

func dayTitle(c *aoc.Client, day int) string {
	b, err := os.ReadFile(filepath.Join(dayDir(c, day), "README.md"))
	if err != nil {
		return ""
	}
	if m := dayTitleRe.FindSubmatch(b); m != nil && string(m[1]) != "TBD" {
		return strings.TrimSpace(string(m[1]))
	}
	return ""
}

// --- benchmarks ---

type benchResult struct {
	NsPerOp     float64 `json:"ns_per_op"`
	BytesPerOp  int64   `json:"bytes_per_op"`
	AllocsPerOp int64   `json:"allocs_per_op"`
	CPU         string  `json:"cpu"`
	Go          string  `json:"go"`
	Date        string  `json:"date"`
}

// benchFile is days/dayNN/bench.json: the latest result per part. Running
// one part only replaces that part.
type benchFile struct {
	Parts map[string]benchResult `json:"parts"`
}

// Only BenchmarkPart1/BenchmarkPart2 (with an optional -GOMAXPROCS suffix) are
// recorded: BenchmarkPart1Alt and friends must not overwrite the main result.
var benchLine = regexp.MustCompile(`^Benchmark(Part\d)(?:-\d+)?\s+\d+\s+([\d.]+) ns/op(?:\s+(\d+) B/op\s+(\d+) allocs/op)?`)

func cmdBench(c *aoc.Client, day int, _ *flag.FlagSet) error {
	if err := scaffolded(c, day); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(dayDir(c, day), "input.txt")); err != nil {
		return errors.New("input.txt is missing: benchmarks run on the real input")
	}
	pattern := "."
	if *partFlag == 1 || *partFlag == 2 {
		pattern = fmt.Sprintf("^BenchmarkPart%d$", *partFlag)
	}
	cmd := exec.Command("go", "test", "-run", "^$", "-bench", pattern, "-benchmem", "-count", "1",
		fmt.Sprintf("./days/day%02d", day))
	cmd.Dir = c.Root
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	os.Stdout.Write(out)
	if err != nil {
		return err
	}

	bf := loadBench(c, day)
	cpu, found := "", 0
	for line := range strings.Lines(string(out)) {
		line = strings.TrimSpace(line)
		if v, ok := strings.CutPrefix(line, "cpu: "); ok {
			cpu = v
		}
		if m := benchLine.FindStringSubmatch(line); m != nil {
			ns, _ := strconv.ParseFloat(m[2], 64)
			bpo, _ := strconv.ParseInt(m[3], 10, 64)
			apo, _ := strconv.ParseInt(m[4], 10, 64)
			bf.Parts[strings.ToLower(m[1])] = benchResult{
				NsPerOp: ns, BytesPerOp: bpo, AllocsPerOp: apo,
				CPU: cpu, Go: runtime.Version(), Date: time.Now().Format(time.DateOnly),
			}
			found++
		}
	}
	if found == 0 {
		return errors.New("no benchmark results parsed")
	}
	j, err := json.MarshalIndent(bf, "", "  ")
	if err != nil {
		return err
	}
	if err := aoc.WriteFileAtomic(filepath.Join(dayDir(c, day), "bench.json"), append(j, '\n')); err != nil {
		return err
	}

	readme := filepath.Join(dayDir(c, day), "README.md")
	if b, err := os.ReadFile(readme); err == nil {
		var t strings.Builder
		t.WriteString("| Part | Time/op | Memory/op | Allocs/op | Measured |\n| :-: | --: | --: | --: | :-- |\n")
		for _, p := range []string{"part1", "part2"} {
			if r, ok := bf.Parts[p]; ok {
				fmt.Fprintf(&t, "| %s | %s | %s | %d | %s, %s, %s |\n", p[4:], fmtDuration(r.NsPerOp),
					fmtBytes(r.BytesPerOp), r.AllocsPerOp, r.CPU, r.Go, r.Date)
			}
		}
		if s, err := replaceBlock(string(b), "bench", t.String()); err == nil {
			_ = aoc.WriteFileAtomic(readme, []byte(s))
		}
	}
	fmt.Printf("\nSaved %s/bench.json; run `make readme` to update the table.\n", rel(c, dayDir(c, day)))
	return nil
}

func loadBench(c *aoc.Client, day int) benchFile {
	bf := benchFile{}
	if b, err := os.ReadFile(filepath.Join(dayDir(c, day), "bench.json")); err == nil {
		_ = json.Unmarshal(b, &bf)
	}
	if bf.Parts == nil {
		bf.Parts = map[string]benchResult{}
	}
	return bf
}

func benchCell(c *aoc.Client, day int) string {
	bf := loadBench(c, day)
	if len(bf.Parts) == 0 {
		return " "
	}
	cell := func(p string) string {
		if r, ok := bf.Parts[p]; ok {
			return fmtDuration(r.NsPerOp)
		}
		return "–"
	}
	return cell("part1") + " / " + cell("part2")
}

func fmtDuration(ns float64) string {
	d := time.Duration(ns)
	switch {
	case d < time.Microsecond:
		return fmt.Sprintf("%.0f ns", ns)
	case d < time.Millisecond:
		return fmt.Sprintf("%.1f µs", ns/1e3)
	case d < time.Second:
		return fmt.Sprintf("%.1f ms", ns/1e6)
	default:
		return fmt.Sprintf("%.2f s", ns/1e9)
	}
}

func fmtBytes(n int64) string {
	switch {
	case n < 1<<10:
		return fmt.Sprintf("%d B", n)
	case n < 1<<20:
		return fmt.Sprintf("%.1f KiB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
	}
}

// --- status ---

var statusOffline *bool

func setupStatus(fs *flag.FlagSet) {
	statusOffline = fs.Bool("offline", false, "do not contact adventofcode.com, show stars.json as is")
}

// cmdStatus refreshes the stars from the leaderboard like `readme` (at most
// every 15 minutes), so it is the authoritative "is this day solved?" check.
func cmdStatus(c *aoc.Client, _ int, _ *flag.FlagSet) error {
	p, err := c.LoadProgress()
	if err != nil {
		return err
	}
	if !*statusOffline {
		before := p.FetchedAt
		if p, err = c.RefreshProgress(p); err != nil {
			fmt.Fprintf(os.Stderr, "warning: leaderboard: %v (showing .aoc/stars.json)\n", err)
		}
		if !p.FetchedAt.Equal(before) {
			if err := c.SaveProgress(p); err != nil {
				return err
			}
		}
	}
	stars := p.Days
	fmt.Printf("Advent of Code %d — %d⭐  %s\n\n", aoc.Year, stars.Total(), progressBar(stars))
	for d := 1; d <= aoc.Days; d++ {
		u := aoc.Unlock(d)
		state := "unlocked"
		if time.Now().Before(u) {
			left := time.Until(u)
			state = fmt.Sprintf("in %dd %02dh%02dm", int(left.Hours())/24, int(left.Hours())%24, int(left.Minutes())%60)
		}
		_, hasDir := os.Stat(dayDir(c, d))
		_, hasInput := os.Stat(filepath.Join(dayDir(c, d), "input.txt"))
		fmt.Printf("  day %2d  %-4s  %-16s  %s  scaffold:%-3v input:%v  %s\n",
			d, strings.Repeat("⭐", stars[d]), u.Local().Format("Mon Jan 2 15:04"), state,
			hasDir == nil, hasInput == nil, dayTitle(c, d))
	}
	if !c.HasSession() {
		fmt.Println("\nNo session cookie configured: see README → Setup.")
	}
	return nil
}
