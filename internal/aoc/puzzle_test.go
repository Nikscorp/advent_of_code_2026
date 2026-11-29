package aoc

import (
	"strings"
	"testing"
)

// A synthetic page with the same structure as adventofcode.com puzzle pages
// (real puzzle text must not be redistributed).
const page = `<html><body><main>
<article class="day-desc"><h2>--- Day 3: Tiny Test ---</h2>
<p>Some <em>story</em> with a <a href="/2026/about">link</a> and an <span title="easter egg">egg</span>.</p>
<p>For example:</p>
<pre><code>1 2
3 4
</code></pre>
<ul><li>first <code>a</code></li><li>second</li></ul>
<p>The sum is <code><em>10</em></code>. <em>What is the sum?</em></p>
</article>
<p>Your puzzle answer was <code>4242</code>.</p>
<article class="day-desc"><h2 id="part2">--- Part Two ---</h2>
<p>Now multiply: <code><em>24</em></code>.</p>
</article>
<p>Your puzzle answer was <code>99</code>.</p>
</main></body></html>`

func TestParsePuzzle(t *testing.T) {
	p, err := ParsePuzzle(3, []byte(page))
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "Tiny Test" {
		t.Errorf("title = %q", p.Title)
	}
	if len(p.Parts) != 2 {
		t.Fatalf("parts = %d", len(p.Parts))
	}
	if len(p.Examples) != 1 || p.Examples[0] != "1 2\n3 4" {
		t.Errorf("examples = %q", p.Examples)
	}
	if got := strings.Join(p.ExampleAnswers, ","); got != "10,24" {
		t.Errorf("example answers = %q", got)
	}
	if got := strings.Join(p.Answers, ","); got != "4242,99" {
		t.Errorf("answers = %q", got)
	}
	md := p.Markdown()
	for _, want := range []string{
		"# Day 3: Tiny Test",
		"[link](https://adventofcode.com/2026/about)",
		"egg _(easter egg)_",
		"```\n1 2\n3 4\n```",
		"- first `a`",
		"**`10`**",
		"> Your puzzle answer was `99`.",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown lacks %q:\n%s", want, md)
		}
	}
}

func TestUnlock(t *testing.T) {
	if got := Unlock(1).Format("2006-01-02 15:04 MST"); got != "2026-12-01 05:00 UTC" {
		t.Errorf("Unlock(1) = %s", got)
	}
}

func TestContradicts(t *testing.T) {
	high := submission{Answer: "100", Message: "That's not the right answer; your answer is too high."}
	low := submission{Answer: "10", Message: "That's not the right answer; your answer is too low."}
	for _, tc := range []struct {
		answer string
		prev   submission
		bad    bool
	}{
		{"100", high, true},
		{"150", high, true},
		{"99", high, false},
		{"10", low, true},
		{"5", low, true},
		{"11", low, false},
		{"abc", high, false},
	} {
		if err := contradicts(tc.answer, tc.prev); (err != nil) != tc.bad {
			t.Errorf("contradicts(%s, %s) = %v", tc.answer, tc.prev.Answer, err)
		}
	}
}
