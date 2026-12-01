package pi

import (
	"os"
	"path/filepath"
	"testing"

	"mygo-work/internal/agent"
)

func TestSearchSessionFiles(t *testing.T) {
	runtime, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store := runtime.storage("/project")
	if err := os.MkdirAll(store, 0700); err != nil {
		t.Fatal(err)
	}
	sessionFile := filepath.Join(store, "session.jsonl")
	lines := `{"role":"user","content":"Please fix the smoke test"}
{"role":"assistant","content":[{"type":"text","text":"Smoke file created successfully"}]}
{"role":"toolResult","toolCallId":"t1","content":[{"type":"text","text":"Smoke file created in a tool"}]}
`
	if err := os.WriteFile(sessionFile, []byte(lines), 0600); err != nil {
		t.Fatal(err)
	}
	runtime.sessions["session"] = sessionRecord{
		Session: agent.Session{ID: "session", Directory: "/project", Title: "Smoke task", Updated: 1},
		File:    "session.jsonl",
	}
	hits, err := runtime.Search(t.Context(), "/project", false, "file created")
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Snippet == "" || hits[0].Session.ID != "session" {
		t.Fatalf("Search() = %+v", hits)
	}
	if hits, err = runtime.Search(t.Context(), "/project", false, "smoke task"); err != nil || len(hits) != 1 || hits[0].Snippet != "" {
		t.Fatalf("title Search() = %+v, %v", hits, err)
	}
	if hits, err = runtime.Search(t.Context(), "/project", false, "missing"); err != nil || len(hits) != 0 {
		t.Fatalf("missing Search() = %+v, %v", hits, err)
	}
	if hits, err = runtime.Search(t.Context(), "/other", false, "smoke"); err != nil || len(hits) != 0 {
		t.Fatalf("other workspace Search() = %+v, %v", hits, err)
	}
}
