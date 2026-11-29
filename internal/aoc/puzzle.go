package aoc

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Puzzle is the parsed puzzle page.
type Puzzle struct {
	Day      int
	Title    string   // "Historian Hysteria", without the "--- Day 1: " decoration
	Parts    []string // Markdown of each unlocked part (1 or 2 entries)
	Examples []string // contents of <pre><code> blocks, in page order
	// ExampleAnswers holds, per part, the last <code><em>…</em></code> of the
	// part's text: by AoC convention that is usually the example answer.
	ExampleAnswers []string
	// Answers holds the accepted answers shown as "Your puzzle answer was …".
	Answers []string
}

var titleRe = regexp.MustCompile(`^--- Day \d+: (.*) ---$`)

// ParsePuzzle extracts the parts, examples and answers from a puzzle page.
func ParsePuzzle(day int, page []byte) (*Puzzle, error) {
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return nil, err
	}
	p := &Puzzle{Day: day}

	for n := range doc.Descendants() {
		switch {
		case n.DataAtom == atom.Article && hasClass(n, "day-desc"):
			if p.Title == "" {
				if h2 := firstChild(n, atom.H2); h2 != nil {
					t := strings.TrimSpace(textOf(h2))
					if m := titleRe.FindStringSubmatch(t); m != nil {
						t = m[1]
					}
					p.Title = t
				}
			}
			var md strings.Builder
			renderMarkdown(&md, n)
			p.Parts = append(p.Parts, cleanMarkdown(md.String()))
			p.ExampleAnswers = append(p.ExampleAnswers, lastEmphasizedCode(n))
			for pre := range n.Descendants() {
				if pre.DataAtom == atom.Pre {
					p.Examples = append(p.Examples, strings.TrimRight(textOf(pre), "\n"))
				}
			}
		case n.DataAtom == atom.P && strings.HasPrefix(textOf(n), "Your puzzle answer was"):
			if code := firstChild(n, atom.Code); code != nil {
				p.Answers = append(p.Answers, textOf(code))
			}
		}
	}
	if len(p.Parts) == 0 {
		return nil, fmt.Errorf("day %d: no <article class=day-desc> on the page", day)
	}
	return p, nil
}

// Markdown renders the puzzle as a single document for puzzle.md.
func (p *Puzzle) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Day %d: %s\n\n<https://adventofcode.com/%d/day/%d>\n\n", p.Day, p.Title, Year, p.Day)
	for i, part := range p.Parts {
		if i > 0 {
			b.WriteString("\n---\n\n")
		}
		b.WriteString(part)
		if i < len(p.Answers) {
			fmt.Fprintf(&b, "\n> Your puzzle answer was `%s`.\n", p.Answers[i])
		}
	}
	return b.String()
}

func hasClass(n *html.Node, class string) bool {
	for _, a := range n.Attr {
		if a.Key == "class" && strings.Contains(" "+a.Val+" ", " "+class+" ") {
			return true
		}
	}
	return false
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func firstChild(n *html.Node, a atom.Atom) *html.Node {
	for d := range n.Descendants() {
		if d.DataAtom == a {
			return d
		}
	}
	return nil
}

func textOf(n *html.Node) string {
	var b strings.Builder
	for d := range n.Descendants() {
		if d.Type == html.TextNode {
			b.WriteString(d.Data)
		}
	}
	return b.String()
}

func lastEmphasizedCode(article *html.Node) string {
	last := ""
	for n := range article.Descendants() {
		if n.DataAtom == atom.Code {
			if em := firstChild(n, atom.Em); em != nil && n.Parent.DataAtom != atom.Pre {
				last = textOf(em)
			}
		}
	}
	return last
}

func renderMarkdown(b *strings.Builder, n *html.Node) {
	for c := range n.ChildNodes() {
		renderNode(b, c)
	}
}

func renderNode(b *strings.Builder, n *html.Node) {
	switch n.Type {
	case html.TextNode:
		b.WriteString(n.Data)
		return
	case html.ElementNode:
	default:
		return
	}
	switch n.DataAtom {
	case atom.H2:
		b.WriteString("## ")
		renderMarkdown(b, n)
		b.WriteString("\n\n")
	case atom.P:
		renderMarkdown(b, n)
		b.WriteString("\n\n")
	case atom.Pre:
		b.WriteString("```\n")
		b.WriteString(strings.TrimRight(textOf(n), "\n"))
		b.WriteString("\n```\n\n")
	case atom.Code:
		t := textOf(n)
		if firstChild(n, atom.Em) != nil {
			fmt.Fprintf(b, "**`%s`**", t)
		} else {
			fmt.Fprintf(b, "`%s`", t)
		}
	case atom.Em:
		b.WriteString("**")
		renderMarkdown(b, n)
		b.WriteString("**")
	case atom.A:
		b.WriteString("[")
		renderMarkdown(b, n)
		fmt.Fprintf(b, "](%s)", absURL(attr(n, "href")))
	case atom.Ul:
		for li := range n.ChildNodes() {
			if li.DataAtom == atom.Li {
				b.WriteString("- ")
				var item strings.Builder
				renderMarkdown(&item, li)
				b.WriteString(strings.TrimSpace(item.String()))
				b.WriteString("\n")
			}
		}
		b.WriteString("\n")
	case atom.Span:
		// Easter-egg titles live in <span title="…">; keep them visible.
		renderMarkdown(b, n)
		if t := attr(n, "title"); t != "" {
			fmt.Fprintf(b, " _(%s)_", t)
		}
	default:
		renderMarkdown(b, n)
	}
}

func absURL(href string) string {
	switch {
	case strings.HasPrefix(href, "http"):
		return href
	case strings.HasPrefix(href, "/"):
		return baseURL + href
	default:
		return fmt.Sprintf("%s/%d/day/%s", baseURL, Year, href)
	}
}

var blankLines = regexp.MustCompile(`\n{3,}`)

func cleanMarkdown(s string) string {
	return strings.TrimSpace(blankLines.ReplaceAllString(s, "\n\n")) + "\n"
}
