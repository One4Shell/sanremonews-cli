package sanremonews

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Topic maps a human-readable SanremoNews rubric to its RSS feed path.
type Topic struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
	Path string `json:"path"`
}

// Topics is the public, ordered list of available RSS feeds. The "all" slug is
// the synthetic "Prima Pagina" feed covering every story.
var Topics = []Topic{
	{Name: "Tutte le notizie", Slug: "all", Path: "/links/rss/argomenti/sanremonewsit/rss.xml"},
	{Name: "Cronaca", Slug: "cronaca", Path: "/links/rss/argomenti/cronaca/rss.xml"},
	{Name: "Politica", Slug: "politica", Path: "/links/rss/argomenti/politica-1/rss.xml"},
	{Name: "Eventi", Slug: "eventi", Path: "/links/rss/argomenti/eventi-1/rss.xml"},
	{Name: "Sport", Slug: "sport", Path: "/links/rss/argomenti/sport/rss.xml"},
	{Name: "Attualit\u00e0", Slug: "attualita", Path: "/links/rss/argomenti/altre-notizie/rss.xml"},
	{Name: "Sanit\u00e0", Slug: "sanita", Path: "/links/rss/argomenti/sanita-1/rss.xml"},
	{Name: "Solidariet\u00e0", Slug: "solidarieta", Path: "/links/rss/argomenti/solidarieta-2/rss.xml"},
	{Name: "Economia", Slug: "economia", Path: "/links/rss/argomenti/economia/rss.xml"},
	{Name: "Scuola", Slug: "scuola", Path: "/links/rss/argomenti/scuola-1/rss.xml"},
	{Name: "Al Direttore", Slug: "al-direttore", Path: "/links/rss/argomenti/al-direttore-1/rss.xml"},
	{Name: "Agenda manifestazioni", Slug: "agenda", Path: "/links/rss/argomenti/agenda-manifestazioni/rss.xml"},
	{Name: "Ventimiglia Vallecrosia Bordighera", Slug: "ventimiglia", Path: "/links/rss/argomenti/ventimiglia-vallecrosia-bordighera/rss.xml"},
	{Name: "Sanremo Ospedaletti", Slug: "sanremo", Path: "/links/rss/argomenti/sanremo-ospedaletti/rss.xml"},
	{Name: "Arma Taggia Valle Argentina", Slug: "arma-taggia", Path: "/links/rss/argomenti/arma-taggia-valle-argentina/rss.xml"},
	{Name: "Riva Santo Stefano", Slug: "riva-santo-stefano", Path: "/links/rss/argomenti/riva-santo-stefano/rss.xml"},
	{Name: "Festival di Sanremo", Slug: "festival-sanremo", Path: "/links/rss/argomenti/festival-di-sanremo/rss.xml"},
}

// ResolveTopic returns the Topic matching slug, or (Topic, false) if unknown.
func ResolveTopic(slug string) (Topic, bool) {
	for _, t := range Topics {
		if t.Slug == slug {
			return t, true
		}
	}
	return Topic{}, false
}

// rss is the RSS 2.0 document as served by the site.
type rss struct {
	XMLName xml.Name `xml:"rss"`
	Channel struct {
		Title       string `xml:"title"`
		Link        string `xml:"link"`
		Description string `xml:"description"`
		Items       []rssItem `xml:"item"`
	} `xml:"channel"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	Description string `xml:"description"`
	Enclosure   struct {
		URL  string `xml:"url,attr"`
		Type string `xml:"type,attr"`
	} `xml:"enclosure"`
	PubDate  string `xml:"pubDate"`
	Category string `xml:"category"`
}

// Item is the stable, JSON-facing shape of a headline.
type Item struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	GUID        string `json:"guid,omitempty"`
	Summary     string `json:"summary,omitempty"`
	ImageURL    string `json:"image_url,omitempty"`
	Category    string `json:"category,omitempty"`
	PublishedAt string `json:"published_at,omitempty"`
}

// rssTimeLayouts are the date formats the site emits in pubDate.
var rssTimeLayouts = []string{
	time.RFC1123Z,
	time.RFC1123,
	"Mon, 02 Jan 2006 15:04:05 -0700",
	"Mon, 2 Jan 2006 15:04:05 -0700",
	time.RFC822Z,
	time.RFC822,
}

func parseRSSDate(raw string) string {
	if raw == "" {
		return ""
	}
	for _, layout := range rssTimeLayouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC().Format(time.RFC3339)
		}
	}
	return raw
}

// DecodeItems parses an RSS document body into stable Items.
func DecodeItems(r io.Reader) ([]Item, error) {
	var doc rss
	dec := xml.NewDecoder(r)
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("parse rss: %w", err)
	}
	items := make([]Item, 0, len(doc.Channel.Items))
	for _, it := range doc.Channel.Items {
		url := it.Link
		if url == "" {
			url = it.GUID
		}
		img := it.Enclosure.URL
		switch it.Enclosure.Type {
		case "image/jpeg", "image/png", "image/gif", "image/webp":
		case "":
		default:
			img = ""
		}
		items = append(items, Item{
			Title:       unescapeText(it.Title),
			URL:         url,
			GUID:        it.GUID,
			Summary:     stripHTML(unescapeText(it.Description)),
			ImageURL:    img,
			Category:    it.Category,
			PublishedAt: parseRSSDate(it.PubDate),
		})
	}
	return items, nil
}

// FetchItems retrieves and decodes the feed at path from a client.
type Doer interface {
	DoGet(fullURL string) (*http.Response, error)
	BaseURL() string
}

// FetchItemsURL fetches an absolute RSS URL and decodes it.
func FetchItemsURL(c Doer, fullURL string) ([]Item, error) {
	resp, err := c.DoGet(fullURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("feed returned HTTP %d", resp.StatusCode)
	}
	return DecodeItems(resp.Body)
}
