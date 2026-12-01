// Package aoc talks to adventofcode.com politely: every response that can be
// cached is cached under .cache/aoc, every request carries a User-Agent that
// points back to this repository, and nothing is fetched before it unlocks.
package aoc

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	// Year is the event this repository solves.
	Year = 2026
	// Days is the number of puzzles in the event (12 since 2025).
	Days = 12

	baseURL          = "https://adventofcode.com"
	defaultUserAgent = "github.com/Nikscorp/advent_of_code_2026 (Go tooling in cmd/aoc)"
)

// ErrNoSession means no session cookie was found.
var ErrNoSession = errors.New("no AoC session: set AOC_SESSION_OP (1Password ref) or AOC_SESSION, or write ~/.config/aoc/session")

// Unlock returns the moment the given day becomes available (midnight EST).
func Unlock(day int) time.Time {
	return time.Date(Year, time.December, day, 5, 0, 0, 0, time.UTC)
}

// Client is a small, rate-friendly adventofcode.com client.
type Client struct {
	Root    string // repository root, cache lives in Root/.cache/aoc
	session string
	http    *http.Client
	ua      string
}

// NewClient finds the repository root and the session cookie. A missing
// session is not an error here: commands that need it report ErrNoSession.
func NewClient() (*Client, error) {
	root, err := FindRoot()
	if err != nil {
		return nil, err
	}
	LoadDotEnv(filepath.Join(root, ".env.local"))
	ua := os.Getenv("AOC_USER_AGENT")
	if ua == "" {
		ua = defaultUserAgent
	}
	return &Client{
		Root:    root,
		session: loadSession(),
		http:    &http.Client{Timeout: 30 * time.Second},
		ua:      ua,
	}, nil
}

// HasSession reports whether a session cookie is configured.
func (c *Client) HasSession() bool { return c.session != "" }

// FindRoot walks up from the working directory to the directory with go.mod.
func FindRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("go.mod not found: run from inside the repository")
		}
		dir = parent
	}
}

// LoadDotEnv sets the variables from a make-style env file (KEY=value per
// line, # starts a comment, no quoting) that are not set yet. The Makefile
// includes .env.local itself; this makes plain `go run ./cmd/aoc` see the same
// settings instead of silently running without a session.
func LoadDotEnv(path string) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for line := range strings.Lines(string(b)) {
		line, _, _ = strings.Cut(line, "#")
		key, value, ok := strings.Cut(line, "=")
		key = strings.TrimPrefix(strings.TrimSpace(key), "export ")
		key = strings.TrimSpace(strings.TrimRight(key, ":? ")) // KEY := v, KEY ?= v
		if !ok || key == "" {
			continue
		}
		if _, set := os.LookupEnv(key); !set {
			_ = os.Setenv(key, strings.TrimSpace(value))
		}
	}
}

func loadSession() string {
	if s := strings.TrimSpace(os.Getenv("AOC_SESSION")); s != "" {
		return s
	}
	// A 1Password reference, e.g. op://nivoynov-infra/advent-of-code/session.
	// Read lazily on every run, so the cookie never sits in a file.
	if ref := strings.TrimSpace(os.Getenv("AOC_SESSION_OP")); ref != "" {
		out, err := exec.Command("op", "read", "--no-newline", ref).Output()
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: op read %s: %v (is 1Password unlocked?)\n", ref, err)
			return ""
		}
		return strings.TrimSpace(string(out))
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	for _, p := range []string{
		filepath.Join(home, ".config", "aoc", "session"),
		filepath.Join(home, ".config", "aocd", "token"), // advent-of-code-data compatible
	} {
		if b, err := os.ReadFile(p); err == nil {
			if s := strings.TrimSpace(string(b)); s != "" {
				return s
			}
		}
	}
	return ""
}

// CacheDir is where downloaded pages and inputs are stored.
func (c *Client) CacheDir() string { return filepath.Join(c.Root, ".cache", "aoc") }

func (c *Client) cachePath(name string) string { return filepath.Join(c.CacheDir(), name) }

// cached returns the cache file content if it exists and is younger than ttl
// (ttl <= 0 means forever).
func (c *Client) cached(name string, ttl time.Duration) ([]byte, bool) {
	p := c.cachePath(name)
	st, err := os.Stat(p)
	if err != nil {
		return nil, false
	}
	if ttl > 0 && time.Since(st.ModTime()) > ttl {
		return nil, false
	}
	b, err := os.ReadFile(p)
	return b, err == nil
}

func (c *Client) store(name string, b []byte) error {
	return WriteFileAtomic(c.cachePath(name), b)
}

// WriteFileAtomic writes via a temp file and rename, so a failed or
// interrupted write never leaves a truncated cache entry behind.
func WriteFileAtomic(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func (c *Client) do(method, path string, form url.Values) ([]byte, error) {
	if c.session == "" {
		return nil, ErrNoSession
	}
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequest(method, baseURL+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.ua)
	req.AddCookie(&http.Cookie{Name: "session", Value: c.session})
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	switch resp.StatusCode {
	case http.StatusOK:
		return b, nil
	case http.StatusNotFound:
		return nil, fmt.Errorf("%s %s: 404 (not unlocked yet?)", method, path)
	case http.StatusBadRequest, http.StatusInternalServerError:
		return nil, fmt.Errorf("%s %s: %s (session cookie expired?)", method, path, resp.Status)
	default:
		return nil, fmt.Errorf("%s %s: %s", method, path, resp.Status)
	}
}

func checkUnlocked(day int) error {
	if day < 1 || day > Days {
		return fmt.Errorf("day must be 1..%d, got %d", Days, day)
	}
	if u := Unlock(day); time.Now().Before(u) {
		return fmt.Errorf("day %d unlocks in %s (at %s local time)",
			day, time.Until(u).Round(time.Second), u.Local().Format("Jan 2 15:04"))
	}
	return nil
}

// Input returns the personal puzzle input. It is downloaded once and then
// served from the cache forever: inputs never change.
func (c *Client) Input(day int) ([]byte, error) {
	name := fmt.Sprintf("day%02d/input.txt", day)
	if b, ok := c.cached(name, 0); ok {
		return b, nil
	}
	if err := checkUnlocked(day); err != nil {
		return nil, err
	}
	b, err := c.do(http.MethodGet, fmt.Sprintf("/%d/day/%d/input", Year, day), nil)
	if err != nil {
		return nil, err
	}
	// Never cache an error or login page as the input.
	if t := strings.TrimSpace(string(b)); t == "" || looksLikeHTML(t) ||
		strings.HasPrefix(t, "Puzzle inputs differ by user") || strings.HasPrefix(t, "Please don't repeatedly request") {
		return nil, fmt.Errorf("day %d: the input endpoint returned %q, not an input", day, firstLine(t))
	}
	return b, c.store(name, b)
}

// PuzzlePage returns the puzzle HTML. Part 2 only appears after part 1 is
// solved, so the page is cached for a short time only; pass refresh to force.
func (c *Client) PuzzlePage(day int, refresh bool) ([]byte, error) {
	name := fmt.Sprintf("day%02d/puzzle.html", day)
	if !refresh {
		if b, ok := c.cached(name, 5*time.Minute); ok {
			return b, nil
		}
	}
	if err := checkUnlocked(day); err != nil {
		return nil, err
	}
	b, err := c.do(http.MethodGet, fmt.Sprintf("/%d/day/%d", Year, day), nil)
	if err != nil {
		return nil, err
	}
	return b, c.store(name, b)
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	if len(s) > 80 {
		s = s[:80] + "…"
	}
	return s
}

// looksLikeHTML spots an HTML page; inputs may legitimately start with "<"
// (2022 day 17 is a line of "<" and ">").
func looksLikeHTML(s string) bool {
	head := strings.ToLower(s[:min(len(s), 512)])
	return strings.Contains(head, "<!doctype html") || strings.Contains(head, "<html") || strings.Contains(head, "<head")
}
