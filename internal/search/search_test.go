package search

import (
	"strings"
	"testing"
)

func TestSnippet(t *testing.T) {
	text := "The agent wrote the file. " + strings.Repeat("padding ", 20) + "Smoke file created successfully."
	snippet, ok := Snippet(text, "smoke FILE")
	if !ok {
		t.Fatal("Snippet did not find a case-insensitive match")
	}
	if !strings.Contains(snippet, "Smoke file created") || len(snippet) > 180 {
		t.Fatalf("Snippet() = %q", snippet)
	}
	if _, ok := Snippet(text, "missing"); ok {
		t.Fatal("Snippet found text that is not there")
	}
	if _, ok := Snippet("", "query"); ok {
		t.Fatal("Snippet matched empty text")
	}
	if _, ok := Snippet(text, "   "); ok {
		t.Fatal("Snippet matched an empty query")
	}
}

func TestSnippetCollapsesWhitespace(t *testing.T) {
	snippet, ok := Snippet("line one\n\nline\ttwo", "line two")
	if !ok || snippet != "line one line two" {
		t.Fatalf("Snippet() = %q, %v", snippet, ok)
	}
}
