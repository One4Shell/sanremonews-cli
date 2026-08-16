package sanremonews

import (
	"html"
	"regexp"
	"strings"
)

// stripHTML removes tags and unescapes entities from a rich-text fragment.
func stripHTML(s string) string {
	s = strings.ReplaceAll(s, "<br>", "\n")
	s = strings.ReplaceAll(s, "<br/>", "\n")
	s = strings.ReplaceAll(s, "<br />", "\n")
	s = strings.ReplaceAll(s, "</p>", "\n")
	re := regexp.MustCompile(`<[^>]+>`)
	s = re.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	return strings.Join(strings.Fields(s), " ")
}

// unescapeText decodes HTML entities in a plain-text field.
func unescapeText(s string) string {
	return strings.TrimSpace(html.UnescapeString(s))
}
