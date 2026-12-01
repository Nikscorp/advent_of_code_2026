package main

import (
	"strings"
	"testing"
	"time"

	"github.com/Nikscorp/advent_of_code_2026/internal/aoc"
)

func TestReplaceBlock(t *testing.T) {
	in := "a\n<!-- aoc:x -->\nold\n<!-- /aoc:x -->\nb"
	got, err := replaceBlock(in, "x", "new\n")
	if err != nil {
		t.Fatal(err)
	}
	if want := "a\n<!-- aoc:x -->\nnew\n<!-- /aoc:x -->\nb"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if _, err := replaceBlock("no markers", "x", ""); err == nil {
		t.Error("want an error without markers")
	}
}

func TestTemplateData(t *testing.T) {
	d := templateData(4, &aoc.Puzzle{Title: "T", Examples: []string{"a`b"}, ExampleAnswers: []string{"42"}})
	if d.Example != `"a`+"`"+`b"` || d.Want1 != "42" || !d.ExampleGuessed {
		t.Errorf("unexpected %+v", d)
	}
	d = templateData(4, &aoc.Puzzle{Title: "T", Examples: []string{"x"}, ExampleAnswers: []string{"abc"}})
	if d.Example != "`x`" || d.Want1 != `"abc"` {
		t.Errorf("unexpected %+v", d)
	}
	if d := templateData(4, nil); d.Title != "TBD" || d.Want1 != "nil" {
		t.Errorf("unexpected %+v", d)
	}
}

func TestProgressBar(t *testing.T) {
	got := progressBar(aoc.Stars{1: 2, 2: 1})
	if !strings.HasPrefix(got, "★☆·") || !strings.HasSuffix(got, " 12%") {
		t.Errorf("got %q", got)
	}
}

func TestFmtDuration(t *testing.T) {
	for ns, want := range map[float64]string{500: "500 ns", 1500: "1.5 µs", 2.5e6: "2.5 ms", 3e9: "3.00 s"} {
		if got := fmtDuration(ns); got != want {
			t.Errorf("fmtDuration(%v) = %q, want %q", ns, got, want)
		}
	}
}

func TestGoAnswer(t *testing.T) {
	for in, want := range map[string]string{"143": "143", "-5": "-5", "08": `"08"`, "010": `"010"`, "abc": `"abc"`, "1,2": `"1,2"`} {
		if got := goAnswer(in); got != want {
			t.Errorf("goAnswer(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestScaffold(t *testing.T) {
	c := &aoc.Client{Root: t.TempDir()}
	p := &aoc.Puzzle{Title: "Tricky `Title`", Examples: []string{"a`b\n\tc"}, ExampleAnswers: []string{"007"}}
	if err := scaffold(c, 3, templateData(3, p)); err != nil {
		t.Fatal(err)
	}
	if err := scaffold(c, 3, templateData(3, nil)); err != nil { // second run keeps files
		t.Fatal(err)
	}
}

func TestResolveDay(t *testing.T) {
	at := func(s string) time.Time { tm, _ := time.Parse(time.RFC3339, s); return tm }
	for _, tc := range []struct {
		flag     string
		now      string
		upcoming bool
		want     int
		err      bool
	}{
		{"08", "2026-06-01T00:00:00Z", false, 8, false},
		{"12", "2026-06-01T00:00:00Z", false, 12, false},
		{"13", "2026-06-01T00:00:00Z", false, 0, true},
		{"0x3", "2026-06-01T00:00:00Z", false, 0, true},
		{"", "2026-12-03T04:59:59Z", false, 2, false},
		{"", "2026-12-03T05:00:00Z", false, 3, false},
		{"", "2026-11-30T12:00:00Z", false, 0, true},
		{"", "2026-11-30T12:00:00Z", true, 1, false},
		{"", "2026-12-03T04:59:59Z", true, 3, false},
		{"", "2026-12-03T05:00:01Z", true, 3, false},
		{"", "2026-12-03T06:00:01Z", true, 4, false},
		{"", "2026-12-12T06:00:00Z", true, 0, true},
		{"", "2026-12-14T12:00:00Z", false, 0, true},
	} {
		got, err := resolveDay(tc.flag, at(tc.now), tc.upcoming)
		if got != tc.want || (err != nil) != tc.err {
			t.Errorf("resolveDay(%q, %s, %v) = %d, %v", tc.flag, tc.now, tc.upcoming, got, err)
		}
	}
}

func TestBenchLine(t *testing.T) {
	for line, want := range map[string]string{
		"BenchmarkPart1-10    	   14485	     81574 ns/op	   90520 B/op	      62 allocs/op": "Part1",
		"BenchmarkPart2    	   14485	     81574 ns/op":                                     "Part2",
		"BenchmarkPart1Alt-10 	   14485	     81574 ns/op	   90520 B/op	      62 allocs/op": "",
		"BenchmarkPart2Alt    	   14485	     81574 ns/op":                                  "",
	} {
		got := ""
		if m := benchLine.FindStringSubmatch(line); m != nil {
			got = m[1]
		}
		if got != want {
			t.Errorf("%q: got %q, want %q", line, got, want)
		}
	}
}
