package sanremonews

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// Article is the stable, JSON-facing shape of a full news article.
type Article struct {
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle,omitempty"`
	URL         string `json:"url"`
	Category    string `json:"category,omitempty"`
	Description string `json:"description,omitempty"`
	Author      string `json:"author,omitempty"`
	ImageURL    string `json:"image_url,omitempty"`
	PublishedAt string `json:"published_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
	Body        string `json:"body"`
}

// newsLD mirrors the subset of schema.org/NewsArticle the site embeds.
type newsLD struct {
	Type          string `json:"@type"`
	Headline      string `json:"headline"`
	URL           string `json:"url"`
	Section       string `json:"articleSection"`
	DatePublished string `json:"datePublished"`
	DateModified  string `json:"dateModified"`
	Description   string `json:"description"`
	Author        struct {
		Name string `json:"name"`
	} `json:"author"`
	Image struct {
		URL string `json:"url"`
	} `json:"image"`
}

// DecodeArticle parses the raw HTML of an article page into a stable Article.
func DecodeArticle(r io.Reader, fallbackURL string) (*Article, error) {
	doc, err := html.Parse(r)
	if err != nil {
		return nil, fmt.Errorf("parse article html: %w", err)
	}

	art := &Article{URL: fallbackURL}

	if ld := findNewsLD(doc); ld != nil {
		art.Title = ld.Headline
		art.URL = firstNonEmpty(ld.URL, fallbackURL)
		art.Category = ld.Section
		art.Description = ld.Description
		art.Author = ld.Author.Name
		art.ImageURL = ld.Image.URL
		if ld.DatePublished != "" {
			art.PublishedAt = normalizeRFC3339(ld.DatePublished)
		}
		if ld.DateModified != "" {
			art.UpdatedAt = normalizeRFC3339(ld.DateModified)
		}
	}

	if art.Title == "" {
		art.Title = findFirstClassText(doc, "news-single-item", "h1")
	}
	if art.Subtitle == "" {
		art.Subtitle = findClassText(doc, "subheader")
	}
	if art.Category == "" {
		art.Category = findClassText(doc, "news-catmenu-level1")
	}
	if art.Body == "" {
		art.Body = findClassText(doc, "news-single-content")
	}
	if art.Description == "" {
		art.Description = firstPara(art.Body)
	}

	return art, nil
}

// FetchArticle retrieves and decodes the article page at fullURL.
func FetchArticle(c Doer, fullURL string) (*Article, error) {
	resp, err := c.DoGet(fullURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("article returned HTTP %d", resp.StatusCode)
	}
	return DecodeArticle(resp.Body, fullURL)
}

// findNewsLD walks the tree for the first JSON-LD NewsArticle script block.
func findNewsLD(n *html.Node) *newsLD {
	if n.Type == html.ElementNode && n.Data == "script" {
		t := attr(n, "type")
		if strings.HasPrefix(t, "application/ld+json") {
			raw := textOf(n)
			if strings.Contains(raw, "NewsArticle") {
				var ld newsLD
				if err := json.Unmarshal([]byte(raw), &ld); err == nil && ld.Type == "NewsArticle" {
					return &ld
				}
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if ld := findNewsLD(c); ld != nil {
			return ld
		}
	}
	return nil
}

// findFirstClassText returns the text of the first node with class==cls whose
// descendant tag==tag appears, else empty.
func findFirstClassText(n *html.Node, cls, tag string) string {
	if n.Type == html.ElementNode && hasClass(n, cls) {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode && c.Data == tag {
				return strings.TrimSpace(textOf(c))
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if s := findFirstClassText(c, cls, tag); s != "" {
			return s
		}
	}
	return ""
}

// findClassText returns the concatenated text of the first node with cls.
func findClassText(n *html.Node, cls string) string {
	if n.Type == html.ElementNode && hasClass(n, cls) {
		return strings.TrimSpace(textOf(n))
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if s := findClassText(c, cls); s != "" {
			return s
		}
	}
	return ""
}

func hasClass(n *html.Node, cls string) bool {
	for _, a := range n.Attr {
		if a.Key == "class" {
			for _, c := range strings.Fields(a.Val) {
				if c == cls {
					return true
				}
			}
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

// textOf returns the trimmed inner text, compacting whitespace.
func textOf(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(x *html.Node) {
		if x.Type == html.TextNode {
			b.WriteString(x.Data)
			b.WriteString(" ")
		}
		for c := x.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.Join(strings.Fields(b.String()), " ")
}

func firstPara(body string) string {
	if i := strings.Index(body, ". "); i >= 0 {
		return body[:i+1]
	}
	return body
}

func normalizeRFC3339(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// The site emits offsets like +0200 (RFC3339 without the colon).
	if len(s) >= 5 {
		s = strings.ReplaceAll(s, "+0200", "+02:00")
		s = strings.ReplaceAll(s, "+0100", "+01:00")
		s = strings.ReplaceAll(s, "+0300", "+03:00")
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.UTC().Format(time.RFC3339)
	}
	return s
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
