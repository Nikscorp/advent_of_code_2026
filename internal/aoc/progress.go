package aoc

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Stars maps day -> number of stars earned (0, 1 or 2).
type Stars map[int]int

// Total is the number of stars earned.
func (s Stars) Total() int {
	n := 0
	for _, v := range s {
		n += v
	}
	return n
}

// Completed is the number of days with both stars.
func (s Stars) Completed() int {
	n := 0
	for _, v := range s {
		if v == 2 {
			n++
		}
	}
	return n
}

// Merge returns the per-day maximum of both star maps (stars never go away).
func (s Stars) Merge(o Stars) Stars {
	out := Stars{}
	for d, v := range s {
		out[d] = v
	}
	for d, v := range o {
		out[d] = max(out[d], v)
	}
	return out.valid()
}

// valid drops days outside 1..Days and counts outside 1..2.
func (s Stars) valid() Stars {
	for d, v := range s {
		if d < 1 || d > Days || v < 1 || v > 2 {
			delete(s, d)
		}
	}
	return s
}

// Progress is the committed star state in .aoc/stars.json. It holds only the
// owner's per-day counts and when the leaderboard was last read, never the
// raw leaderboard (which lists other members).
type Progress struct {
	FetchedAt time.Time `json:"fetched_at"` // last leaderboard request, successful or not
	Days      Stars     `json:"days"`
}

const progressFile = ".aoc/stars.json"

// LoadProgress reads .aoc/stars.json merged with local correct submissions.
// A missing file is an empty progress.
func (c *Client) LoadProgress() (Progress, error) {
	p := Progress{Days: Stars{}}
	b, err := os.ReadFile(filepath.Join(c.Root, progressFile))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return p, err
	}
	if err == nil {
		if err := json.Unmarshal(b, &p); err != nil {
			return p, fmt.Errorf("%s: %w", progressFile, err)
		}
	}
	if p.Days == nil {
		p.Days = Stars{}
	}
	p.Days = p.Days.valid().Merge(c.LocalStars())
	return p, nil
}

// SaveProgress writes .aoc/stars.json.
func (c *Client) SaveProgress(p Progress) error {
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return WriteFileAtomic(filepath.Join(c.Root, progressFile), append(b, '\n'))
}

// LeaderboardInterval is AoC's minimum time between leaderboard requests.
const LeaderboardInterval = 15 * time.Minute

// RefreshProgress adds the stars from your private leaderboard (its id is
// your user id, https://adventofcode.com/2026/leaderboard/private) unless it
// was read less than 15 minutes ago. The timestamp lives in the committed
// progress file, so the rule also holds across CI runs.
func (c *Client) RefreshProgress(p Progress) (Progress, error) {
	userID := os.Getenv("AOC_USER_ID")
	switch {
	case userID == "":
		return p, errors.New("set AOC_USER_ID (your numeric AoC user id) to read stars from the leaderboard")
	case !c.HasSession():
		return p, ErrNoSession
	case time.Since(p.FetchedAt) < LeaderboardInterval:
		return p, nil
	}
	// Count the attempt, not the success: failed requests are requests too.
	p.FetchedAt = time.Now().UTC()
	b, err := c.do(http.MethodGet, fmt.Sprintf("/%d/leaderboard/private/view/%s.json", Year, userID), nil)
	if err != nil {
		return p, err
	}
	var lb struct {
		Members map[string]struct {
			CompletionDayLevel map[string]map[string]json.RawMessage `json:"completion_day_level"`
		} `json:"members"`
	}
	if err := json.Unmarshal(b, &lb); err != nil {
		return p, fmt.Errorf("leaderboard json: %w", err)
	}
	m, ok := lb.Members[userID]
	if !ok {
		return p, fmt.Errorf("user %s is not on leaderboard %s: open your private leaderboard page once on the site", userID, userID)
	}
	remote := Stars{}
	for d, levels := range m.CompletionDayLevel {
		if day, err := strconv.Atoi(d); err == nil {
			remote[day] = len(levels)
		}
	}
	p.Days = p.Days.Merge(remote)
	return p, nil
}

// LocalStars returns stars proven by correct submissions made with this tool.
// AoC only accepts part 2 after part 1, so a correct part 2 means two stars.
func (c *Client) LocalStars() Stars {
	stars := Stars{}
	for day := 1; day <= Days; day++ {
		log, err := c.submissions(day)
		if err != nil {
			continue
		}
		for _, s := range log {
			if s.Verdict == Correct.String() {
				stars[day] = max(stars[day], s.Part)
			}
		}
	}
	return stars.valid()
}

// Verdict is the outcome of an answer submission.
type Verdict int

const (
	Unknown Verdict = iota
	Correct
	Wrong
	TooSoon
	WrongLevel
)

func (v Verdict) String() string {
	return [...]string{"unknown", "correct", "wrong", "too soon", "wrong level"}[v]
}

type submission struct {
	Part       int       `json:"part"`
	Answer     string    `json:"answer"`
	Verdict    string    `json:"verdict"`
	Message    string    `json:"message"`
	At         time.Time `json:"at"`
	RetryAfter time.Time `json:"retry_after,omitzero"`
}

func submissionsName(day int) string { return fmt.Sprintf("day%02d/submissions.json", day) }

func (c *Client) submissions(day int) ([]submission, error) {
	b, ok := c.cached(submissionsName(day), 0)
	if !ok {
		return nil, nil
	}
	var log []submission
	if err := json.Unmarshal(b, &log); err != nil {
		return nil, fmt.Errorf("%s is corrupt, fix or delete it: %w", c.cachePath(submissionsName(day)), err)
	}
	return log, nil
}

// Submit posts an answer after local checks: no answer is sent twice, none
// that an earlier "too high"/"too low" rules out, and none during a cooldown
// the server announced. Every reply is logged in .cache/aoc/dayNN.
func (c *Client) Submit(day, part int, answer string) (Verdict, string, error) {
	if err := checkUnlocked(day); err != nil {
		return Unknown, "", err
	}
	if part != 1 && part != 2 {
		return Unknown, "", fmt.Errorf("part must be 1 or 2, got %d", part)
	}
	answer = strings.TrimSpace(answer)
	if answer == "" || strings.ContainsAny(answer, "\n\r\t") {
		return Unknown, "", fmt.Errorf("refusing to submit %q: empty or multi-line", answer)
	}
	log, err := c.submissions(day)
	if err != nil {
		return Unknown, "", err
	}
	for _, s := range log {
		if wait := time.Until(s.RetryAfter); wait > 0 {
			return Unknown, "", fmt.Errorf("AoC asked to wait: %s left", wait.Round(time.Second))
		}
		// Only definitive verdicts rule an answer out; "too soon", "wrong
		// level" (e.g. part 2 still locked) and unknown replies can be retried.
		if s.Part != part || (s.Verdict != Correct.String() && s.Verdict != Wrong.String()) {
			continue
		}
		if s.Answer == answer {
			return Unknown, "", fmt.Errorf("already submitted %q for part %d at %s: %s",
				answer, part, s.At.Local().Format("Jan 2 15:04:05"), s.Verdict)
		}
		if err := contradicts(answer, s); err != nil {
			return Unknown, "", err
		}
	}

	b, err := c.do(http.MethodPost, fmt.Sprintf("/%d/day/%d/answer", Year, day),
		url.Values{"level": {strconv.Itoa(part)}, "answer": {answer}})
	if err != nil {
		return Unknown, "", err
	}
	msg := replyText(b)
	v := verdictOf(msg)
	now := time.Now()
	s := submission{Part: part, Answer: answer, Verdict: v.String(), Message: msg, At: now}
	if wait := retryWait(msg); wait > 0 {
		s.RetryAfter = now.Add(wait)
	}
	log = append(log, s)
	out, err := json.MarshalIndent(log, "", "  ")
	if err != nil {
		return v, msg, err
	}
	if err := c.store(submissionsName(day), out); err != nil {
		return v, msg, err
	}
	if v == Correct {
		// Part 2 text is visible now: drop the cached page.
		_ = os.Remove(c.cachePath(fmt.Sprintf("day%02d/puzzle.html", day)))
	}
	if v == Unknown {
		return v, msg, fmt.Errorf("unrecognised reply, check the site: %q", msg)
	}
	return v, msg, nil
}

// replyText is the text of the reply's <article>, or of the whole page.
func replyText(page []byte) string {
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return strings.TrimSpace(string(page))
	}
	node := doc
	for n := range doc.Descendants() {
		if n.DataAtom == atom.Article {
			node = n
			break
		}
	}
	return strings.Join(strings.Fields(textOf(node)), " ")
}

func verdictOf(msg string) Verdict {
	switch {
	case strings.Contains(msg, "That's the right answer"):
		return Correct
	case strings.Contains(msg, "That's not the right answer"):
		return Wrong
	case strings.Contains(msg, "You gave an answer too recently"):
		return TooSoon
	case strings.Contains(msg, "You don't seem to be solving the right level"):
		return WrongLevel
	}
	return Unknown
}

var (
	leftToWait = regexp.MustCompile(`You have (?:(\d+)m )?(\d+)s left to wait`)
	waitPhrase = regexp.MustCompile(`(?i)wait (one|\d+) minutes?`)
)

// retryWait extracts the cooldown the server announced, if any.
func retryWait(msg string) time.Duration {
	if m := leftToWait.FindStringSubmatch(msg); m != nil {
		mins, _ := strconv.Atoi(m[1])
		secs, _ := strconv.Atoi(m[2])
		return time.Duration(mins)*time.Minute + time.Duration(secs)*time.Second
	}
	if m := waitPhrase.FindStringSubmatch(msg); m != nil {
		n := 1
		if m[1] != "one" {
			n, _ = strconv.Atoi(m[1])
		}
		return time.Duration(n) * time.Minute
	}
	return 0
}

// contradicts refuses an answer that an earlier "too high"/"too low" verdict
// already rules out.
func contradicts(answer string, prev submission) error {
	a, err1 := strconv.ParseInt(answer, 10, 64)
	p, err2 := strconv.ParseInt(prev.Answer, 10, 64)
	if err1 != nil || err2 != nil {
		return nil
	}
	switch {
	case strings.Contains(prev.Message, "too high") && a >= p:
		return fmt.Errorf("%d is not below %d, which was already too high", a, p)
	case strings.Contains(prev.Message, "too low") && a <= p:
		return fmt.Errorf("%d is not above %d, which was already too low", a, p)
	}
	return nil
}
