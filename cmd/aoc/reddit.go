package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Nikscorp/advent_of_code_2026/internal/aoc"
)

var redditLimit *int

func setupReddit(fs *flag.FlagSet) {
	redditLimit = fs.Int("limit", 5, "posts per section")
}

// redditUA follows Reddit's required "<platform>:<app id>:<version> (by /u/<name>)".
func redditUA() string {
	if ua := os.Getenv("REDDIT_USER_AGENT"); ua != "" {
		return ua
	}
	return "go:github.com/Nikscorp/advent_of_code_2026:v1 (personal AoC digest)"
}

type redditPost struct {
	Title     string  `json:"title"`
	Flair     string  `json:"link_flair_text"`
	Score     int     `json:"score"`
	Comments  int     `json:"num_comments"`
	Permalink string  `json:"permalink"`
	URL       string  `json:"url"`
	PostHint  string  `json:"post_hint"`
	Author    string  `json:"author"`
	Created   float64 `json:"created_utc"`
	IsVideo   bool    `json:"is_video"`
	Spoiler   bool    `json:"spoiler"`
}

// cmdReddit prints a Markdown digest of r/adventofcode for one day: the
// solution megathread, the memes, visualizations and the most upvoted rest.
// Posts follow the subreddit's mandatory title format "[2026 Day 5 (Part 2)] …".
func cmdReddit(c *aoc.Client, day int, _ *flag.FlagSet) error {
	r, err := newRedditClient()
	if err != nil {
		return err
	}
	q := fmt.Sprintf(`"%d Day %d" OR "%d Day %02d"`, aoc.Year, day, aoc.Year, day)
	posts, err := r.search(q)
	if err != nil {
		return err
	}
	dayRe := regexp.MustCompile(fmt.Sprintf(`(?i)\b%d day 0?%d\b`, aoc.Year, day))
	posts = slices.DeleteFunc(posts, func(p redditPost) bool { return !dayRe.MatchString(p.Title) })
	slices.SortFunc(posts, func(a, b redditPost) int { return cmp.Compare(b.Score, a.Score) })

	sections := []struct {
		title string
		match func(redditPost) bool
	}{
		{"🧵 Solution megathread", func(p redditPost) bool {
			return hasFlair(p, "megathread") || strings.Contains(strings.ToLower(p.Title), "solutions -❄️-")
		}},
		{"😂 Memes", func(p redditPost) bool { return hasFlair(p, "funny", "meme") }},
		{"🎨 Visualizations", func(p redditPost) bool { return hasFlair(p, "visualization") }},
		{"🚀 Upping the ante", func(p redditPost) bool { return hasFlair(p, "upping the ante") }},
		{"📚 Tutorials", func(p redditPost) bool { return hasFlair(p, "tutorial") }},
		{"🔥 Everything else, top voted", func(p redditPost) bool { return !hasFlair(p, "help", "question") }},
	}
	seen := map[string]bool{}
	fmt.Printf("# r/adventofcode — %d Day %d\n\n_%d matching posts, fetched %s. Spoilers ahead._\n",
		aoc.Year, day, len(posts), time.Now().Format("Jan 2 15:04"))
	for _, s := range sections {
		var picked []redditPost
		for _, p := range posts {
			if !seen[p.Permalink] && s.match(p) && len(picked) < *redditLimit {
				picked = append(picked, p)
				seen[p.Permalink] = true
			}
		}
		if len(picked) == 0 {
			continue
		}
		fmt.Printf("\n## %s\n\n", s.title)
		for _, p := range picked {
			fmt.Printf("- **%s** — ⬆ %d · 💬 %d · [thread](https://www.reddit.com%s)%s\n",
				html.UnescapeString(p.Title), p.Score, p.Comments, p.Permalink, media(p))
		}
	}
	return nil
}

func hasFlair(p redditPost, words ...string) bool {
	f := strings.ToLower(p.Flair)
	for _, w := range words {
		if strings.Contains(f, w) {
			return true
		}
	}
	return false
}

func media(p redditPost) string {
	switch {
	case p.IsVideo:
		return " · 🎬 video"
	case p.PostHint == "image":
		return fmt.Sprintf(" · [🖼 image](%s)", p.URL)
	case p.PostHint == "link" && !strings.Contains(p.URL, "reddit.com"):
		return fmt.Sprintf(" · [🔗 link](%s)", p.URL)
	}
	return ""
}

var errNoRedditAPI = errors.New("no Reddit API access: anonymous .json was shut down in May 2026; " +
	"set REDDIT_CLIENT_ID/REDDIT_CLIENT_SECRET of an approved app, or use the aoc-reddit skill (web search)")

type redditClient struct {
	base, token string
	http        *http.Client
}

// newRedditClient gets an app-only OAuth token for an approved Reddit API
// app (REDDIT_CLIENT_ID, REDDIT_CLIENT_SECRET). Without one there is no
// API path at all: the aoc-reddit skill then uses web search.
func newRedditClient() (*redditClient, error) {
	r := &redditClient{http: &http.Client{Timeout: 20 * time.Second}}
	id, secret := os.Getenv("REDDIT_CLIENT_ID"), os.Getenv("REDDIT_CLIENT_SECRET")
	if id == "" || secret == "" {
		return nil, errNoRedditAPI
	}
	req, _ := http.NewRequest(http.MethodPost, "https://www.reddit.com/api/v1/access_token",
		strings.NewReader(url.Values{"grant_type": {"client_credentials"}}.Encode()))
	req.SetBasicAuth(id, secret)
	req.Header.Set("User-Agent", redditUA())
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := r.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var tok struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil || tok.AccessToken == "" {
		return nil, fmt.Errorf("reddit oauth: %s %s %v (falling back: use the aoc-reddit skill)", resp.Status, tok.Error, err)
	}
	r.base, r.token = "https://oauth.reddit.com", tok.AccessToken
	return r, nil
}

func (r *redditClient) search(q string) ([]redditPost, error) {
	var all []redditPost
	after := ""
	for range 3 { // up to 300 posts
		v := url.Values{
			"q": {q}, "restrict_sr": {"on"}, "sort": {"top"}, "t": {"all"},
			"limit": {"100"}, "raw_json": {"1"},
		}
		if after != "" {
			v.Set("after", after)
		}
		req, _ := http.NewRequest(http.MethodGet, r.base+"/r/adventofcode/search.json?"+v.Encode(), nil)
		req.Header.Set("User-Agent", redditUA())
		req.Header.Set("Authorization", "Bearer "+r.token)
		resp, err := r.http.Do(req)
		if err != nil {
			return nil, err
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden ||
			resp.StatusCode == http.StatusTooManyRequests {
			return nil, errors.New("reddit refused the request (" + resp.Status + "): use the aoc-reddit skill (web search)")
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("reddit: %s", resp.Status)
		}
		var listing struct {
			Data struct {
				After    string `json:"after"`
				Children []struct {
					Data redditPost `json:"data"`
				} `json:"children"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &listing); err != nil {
			return nil, fmt.Errorf("reddit json: %w", err)
		}
		for _, ch := range listing.Data.Children {
			all = append(all, ch.Data)
		}
		after = listing.Data.After
		if after == "" {
			break
		}
		time.Sleep(time.Second)
	}
	return all, nil
}
