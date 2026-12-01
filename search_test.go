package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"mygo-work/internal/agent"
	"mygo-work/internal/workspace"
)

type fakeSearchRuntime struct {
	agent.Runtime
	gotDirectory string
	gotArchived  bool
	gotQuery     string
	hits         []agent.SearchHit
}

func (f *fakeSearchRuntime) Search(_ context.Context, directory string, archived bool, query string) ([]agent.SearchHit, error) {
	f.gotDirectory, f.gotArchived, f.gotQuery = directory, archived, query
	return f.hits, nil
}

func TestDesktopSearchSessions(t *testing.T) {
	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	folder, err := store.Add(t.TempDir(), openCodeID)
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakeSearchRuntime{hits: []agent.SearchHit{{Session: agent.Session{ID: "session"}, Snippet: "snippet"}}}
	d := &Desktop{folders: store, runtimes: map[string]agent.Runtime{openCodeID: fake}}
	hits, err := d.SearchSessions(t.Context(), folder.Directory, "query", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Snippet != "snippet" {
		t.Fatalf("SearchSessions() = %+v", hits)
	}
	if fake.gotDirectory != folder.Directory || fake.gotQuery != "query" || !fake.gotArchived {
		t.Fatalf("Search called with %q, %q, %v", fake.gotDirectory, fake.gotQuery, fake.gotArchived)
	}
}

func TestDesktopListFiles(t *testing.T) {
	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "node_modules"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "node_modules", "dep.js"), []byte("x\n"), 0600); err != nil {
		t.Fatal(err)
	}
	folder, err := store.Add(dir, openCodeID)
	if err != nil {
		t.Fatal(err)
	}
	d := &Desktop{folders: store}
	files, err := d.ListFiles(t.Context(), folder.Directory)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(files, []string{"a.txt"}) {
		t.Fatalf("ListFiles() = %v", files)
	}
}
