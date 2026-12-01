// Package search finds and excerpts matches in session text.
package search

import (
	"strings"
	"unicode/utf8"
)

// Snippet reports whether text contains query, ignoring case, and returns a
// short excerpt around the first match with whitespace collapsed.
func Snippet(text, query string) (string, bool) {
	text = strings.Join(strings.Fields(text), " ")
	query = strings.TrimSpace(query)
	if text == "" || query == "" {
		return "", false
	}
	index := strings.Index(strings.ToLower(text), strings.ToLower(query))
	if index < 0 || index > len(text) {
		return "", false
	}
	start := index
	for count := 0; start > 0 && count < 40; count++ {
		_, size := utf8.DecodeLastRuneInString(text[:start])
		start -= size
	}
	end := index + len(query)
	for count := 0; end < len(text) && count < 120; count++ {
		_, size := utf8.DecodeRuneInString(text[end:])
		end += size
	}
	out := strings.TrimSpace(text[start:end])
	if out == "" {
		return "", false
	}
	if start > 0 {
		out = "…" + out
	}
	if end < len(text) {
		out += "…"
	}
	return out, true
}
