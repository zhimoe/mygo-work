package main

import (
	"os"
	"path/filepath"
	"testing"

	"mygo-work/internal/checkpoint"
	"mygo-work/internal/workspace"
)

func TestDesktopCheckpointRestore(t *testing.T) {
	repo := gitRepository(t)
	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	folder, err := store.Add(repo, openCodeID)
	if err != nil {
		t.Fatal(err)
	}
	checkpoints, err := checkpoint.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	d := &Desktop{folders: store, checkpoints: checkpoints}
	if err := os.WriteFile(filepath.Join(folder.Directory, "README.md"), []byte("first change\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder.Directory, "new.txt"), []byte("new\n"), 0600); err != nil {
		t.Fatal(err)
	}
	d.saveCheckpoint(t.Context(), folder.Directory, "session", "first task")
	items, err := d.Checkpoints(t.Context(), folder.Directory, "session")
	if err != nil || len(items) != 1 {
		t.Fatalf("Checkpoints() = %+v, %v", items, err)
	}
	first := items[0]
	if err := os.WriteFile(filepath.Join(folder.Directory, "README.md"), []byte("second change\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(folder.Directory, "new.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder.Directory, "later.txt"), []byte("kept\n"), 0600); err != nil {
		t.Fatal(err)
	}
	d.saveCheckpoint(t.Context(), folder.Directory, "session", "second task")
	if err := d.RestoreCheckpoint(t.Context(), folder.Directory, "session", first.ID); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(folder.Directory, "README.md")); err != nil || string(data) != "first change\n" {
		t.Fatalf("README after restore = %q, %v", data, err)
	}
	if data, err := os.ReadFile(filepath.Join(folder.Directory, "new.txt")); err != nil || string(data) != "new\n" {
		t.Fatalf("new.txt after restore = %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(folder.Directory, "later.txt")); err != nil {
		t.Fatalf("later file should stay on disk: %v", err)
	}
	items, err = d.Checkpoints(t.Context(), folder.Directory, "session")
	if err != nil || len(items) != 3 || items[0].Prompt != "Before restoring a checkpoint" {
		t.Fatalf("Checkpoints() after restore = %+v, %v", items, err)
	}
}
