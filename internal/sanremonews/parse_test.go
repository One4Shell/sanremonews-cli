package sanremonews

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDecodeItems(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "feed-sample.xml"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	items, err := DecodeItems(f)
	if err != nil {
		t.Fatalf("DecodeItems: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}

	first := items[0]
	if first.Title != "Area Sanremo 2026, l'edizione delle prime volte" {
		t.Errorf("title = %q", first.Title)
	}
	if !strings.HasPrefix(first.URL, "https://www.sanremonews.it/2026/08/07/") {
		t.Errorf("url = %q", first.URL)
	}
	if first.Summary != "Il 17 agosto aprono le iscrizioni. A novembre Sanremo sarà il cuore delle selezioni" {
		t.Errorf("summary = %q (HTML entities must be unescaped)", first.Summary)
	}
	if first.ImageURL != "https://www.sanremonews.it/fileadmin/archivio/sanremonews/2026/08/Area_Sanremo.jpg" {
		t.Errorf("image_url = %q", first.ImageURL)
	}
	if first.PublishedAt != "2026-08-16T12:49:46Z" {
		t.Errorf("published_at = %q, want UTC Z form", first.PublishedAt)
	}

	second := items[1]
	if second.ImageURL != "" {
		t.Errorf("second item image_url = %q, want empty", second.ImageURL)
	}
	if second.PublishedAt != "2026-08-01T10:00:00Z" {
		t.Errorf("second published_at = %q", second.PublishedAt)
	}
}

func TestDecodeArticle(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "article-sample.html"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	art, err := DecodeArticle(f, "https://www.sanremonews.it/fallback.html")
	if err != nil {
		t.Fatalf("DecodeArticle: %v", err)
	}
	if art.Title != "Titolo di Prova" {
		t.Errorf("title = %q", art.Title)
	}
	if art.Subtitle != "Sottotitolo di esempio" {
		t.Errorf("subtitle = %q", art.Subtitle)
	}
	if art.Category != "Eventi" {
		t.Errorf("category = %q", art.Category)
	}
	if art.Author != "Redazione" {
		t.Errorf("author = %q", art.Author)
	}
	if art.PublishedAt != "2026-08-16T12:22:33Z" {
		t.Errorf("published_at = %q, want UTC Z", art.PublishedAt)
	}
	if !strings.Contains(art.Body, "Primo paragrafo del corpo dell'articolo.") {
		t.Errorf("body missing first paragraph: %q", art.Body)
	}
	if !strings.Contains(art.Body, "a capo") {
		t.Errorf("body missing second paragraph: %q", art.Body)
	}

	// JSON shape must marshal deterministically (bare object, stable order).
	b, err := json.Marshal(art)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(b), `{"title":`) {
		t.Errorf("json must start with title: %s", b)
	}
}

func TestResolveTopic(t *testing.T) {
	if got, ok := ResolveTopic("all"); !ok || got.Path == "" {
		t.Errorf("all topic missing")
	}
	if _, ok := ResolveTopic("nonsense"); ok {
		t.Errorf("nonsense topic should not resolve")
	}
}