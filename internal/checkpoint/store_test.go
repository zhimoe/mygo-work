package checkpoint

import (
	"strconv"
	"testing"
)

func TestStoreRetentionAndReopen(t *testing.T) {
	dir := t.TempDir()
	store, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	var pruned []Checkpoint
	for i := 0; i < 25; i++ {
		items, err := store.Add("/repo", "session", Checkpoint{ID: strconv.Itoa(i), SHA: "sha" + strconv.Itoa(i)})
		if err != nil {
			t.Fatal(err)
		}
		pruned = append(pruned, items...)
	}
	if len(pruned) != 5 || pruned[0].ID != "0" || pruned[4].ID != "4" {
		t.Fatalf("pruned = %+v", pruned)
	}
	items := store.List("/repo", "session")
	if len(items) != limit || items[0].ID != "24" || items[limit-1].ID != "5" {
		t.Fatalf("List() = %+v", items)
	}
	if _, ok := store.Get("/repo", "session", "5"); !ok {
		t.Fatal("checkpoint 5 was pruned too early")
	}
	if _, ok := store.Get("/repo", "session", "4"); ok {
		t.Fatal("checkpoint 4 should have been pruned")
	}
	if items := store.List("/repo", "other-session"); len(items) != 0 {
		t.Fatalf("other session leaked checkpoints: %+v", items)
	}
	reopened, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if items := reopened.List("/repo", "session"); len(items) != limit || items[0].ID != "24" {
		t.Fatalf("List() after reopen = %+v", items)
	}
}

func TestDeleteSessionCheckpoints(t *testing.T) {
	dir := t.TempDir()
	store, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Add("/repo", "a", Checkpoint{ID: "1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Add("/repo", "b", Checkpoint{ID: "2"}); err != nil {
		t.Fatal(err)
	}
	removed, err := store.Delete("/repo", "a")
	if err != nil || len(removed) != 1 || removed[0].ID != "1" {
		t.Fatalf("Delete() = %+v, %v", removed, err)
	}
	if items := store.List("/repo", "a"); len(items) != 0 {
		t.Fatalf("session a still has checkpoints: %+v", items)
	}
	if items := store.List("/repo", "b"); len(items) != 1 {
		t.Fatalf("session b lost its checkpoint: %+v", items)
	}
	reopened, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if items := reopened.List("/repo", "a"); len(items) != 0 {
		t.Fatalf("deleted checkpoints came back after reopen: %+v", items)
	}
	if removed, err := store.Delete("/repo", "missing"); err != nil || removed != nil {
		t.Fatalf("Delete(missing) = %+v, %v", removed, err)
	}
}

func TestTokenIsStable(t *testing.T) {
	if Token("/repo", "a") != Token("/repo", "a") {
		t.Fatal("Token is not stable")
	}
	if Token("/repo", "a") == Token("/repo", "b") || Token("/repo", "a") == Token("/other", "a") {
		t.Fatal("Token does not separate sessions or directories")
	}
}
