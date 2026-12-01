package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"mygo-work/internal/agent"
	"mygo-work/internal/workspace"
)

type diffRuntime struct {
	agent.Runtime
	diffs []agent.Diff
}

func (d diffRuntime) Diffs(context.Context, string) ([]agent.Diff, error) { return d.diffs, nil }

func TestDesktopChangesCommitAndRevert(t *testing.T) {
	repo := gitRepository(t)
	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	folder, err := store.Add(repo, openCodeID)
	if err != nil {
		t.Fatal(err)
	}
	d := &Desktop{folders: store}
	if err := os.WriteFile(filepath.Join(folder.Directory, "README.md"), []byte("hello\nworld\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder.Directory, "task.txt"), []byte("one\ntwo\n"), 0600); err != nil {
		t.Fatal(err)
	}
	set, err := d.Changes(t.Context(), folder.Directory, "")
	if err != nil {
		t.Fatal(err)
	}
	if !set.Git || set.Branch == "" || len(set.Changes) != 2 {
		t.Fatalf("Changes() = %+v", set)
	}
	statuses := make(map[string]agent.Diff)
	for _, change := range set.Changes {
		statuses[change.File] = change
	}
	if got := statuses["README.md"]; got.Status != "modified" || got.Additions != 1 {
		t.Fatalf("README change = %+v", got)
	}
	if got := statuses["task.txt"]; got.Status != "untracked" || got.Additions != 2 {
		t.Fatalf("task change = %+v", got)
	}
	if err := d.RevertFile(t.Context(), folder.Directory, "README.md", false); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(folder.Directory, "README.md")); err != nil || string(data) != "hello\n" {
		t.Fatalf("README after revert = %q, %v", data, err)
	}
	hash, err := d.Commit(t.Context(), folder.Directory, "commit task file")
	if err != nil || hash == "" {
		t.Fatalf("Commit() = %q, %v", hash, err)
	}
	if set, err = d.Changes(t.Context(), folder.Directory, ""); err != nil || len(set.Changes) != 0 {
		t.Fatalf("Changes() after commit = %+v, %v", set, err)
	}
}

func TestDesktopChangesFallsBackOutsideGit(t *testing.T) {
	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	folder, err := store.Add(t.TempDir(), openCodeID)
	if err != nil {
		t.Fatal(err)
	}
	d := &Desktop{folders: store, runtimes: map[string]agent.Runtime{
		openCodeID: diffRuntime{diffs: []agent.Diff{{File: "from-engine.ts", Status: "modified"}}},
	}}
	set, err := d.Changes(t.Context(), folder.Directory, "session")
	if err != nil {
		t.Fatal(err)
	}
	if set.Git || len(set.Changes) != 1 || set.Changes[0].File != "from-engine.ts" {
		t.Fatalf("Changes() = %+v", set)
	}
	if set, err = d.Changes(t.Context(), folder.Directory, ""); err != nil || len(set.Changes) != 0 {
		t.Fatalf("Changes() without a session = %+v, %v", set, err)
	}
}
