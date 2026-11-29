package aoc

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReplyAndVerdict(t *testing.T) {
	page := `<html><body><main><article><p>That's not the right answer; your answer is too high.
	If you're stuck, ... Please wait one minute before trying again. <a href="/2026/day/3">[Return to Day 3]</a></p></article></main></body></html>`
	msg := replyText([]byte(page))
	if v := verdictOf(msg); v != Wrong {
		t.Errorf("verdict = %v for %q", v, msg)
	}
	if w := retryWait(msg); w != time.Minute {
		t.Errorf("wait = %v", w)
	}
	if w := retryWait("You gave an answer too recently; you have to wait after submitting an answer before trying again. You have 4m 32s left to wait."); w != 4*time.Minute+32*time.Second {
		t.Errorf("wait = %v", w)
	}
	if v := verdictOf(replyText([]byte("<html>something new</html>"))); v != Unknown {
		t.Errorf("unknown page gave %v", v)
	}
}

func TestProgressMerge(t *testing.T) {
	root := t.TempDir()
	c := &Client{Root: root}
	// stars.json says 1 star (part 1 solved in the browser), garbage entries included.
	must(t, os.MkdirAll(filepath.Join(root, ".aoc"), 0o755))
	must(t, os.WriteFile(filepath.Join(root, progressFile), []byte(`{"days":{"1":1,"5":-3,"40":2,"6":9}}`), 0o644))
	// part 2 accepted through the CLI.
	log, _ := json.Marshal([]submission{{Part: 2, Answer: "7", Verdict: Correct.String()}})
	must(t, c.store(submissionsName(1), log))

	p, err := c.LoadProgress()
	must(t, err)
	if len(p.Days) != 1 || p.Days[1] != 2 {
		t.Errorf("days = %v, want map[1:2]", p.Days)
	}
	if p.Days.Total() != 2 || p.Days.Completed() != 1 {
		t.Errorf("total %d completed %d", p.Days.Total(), p.Days.Completed())
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
