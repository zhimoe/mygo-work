package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseNumstat(t *testing.T) {
	stats := parseNumstat("3\t1\tfile.txt\x00" + "2\t0\t\x00old.txt\x00new.txt\x00")
	if got := stats["file.txt"]; got.additions != 3 || got.deletions != 1 {
		t.Fatalf("file.txt = %+v", got)
	}
	if got := stats["new.txt"]; got.additions != 2 || got.deletions != 0 {
		t.Fatalf("renamed new.txt = %+v", got)
	}
}

func TestStatusName(t *testing.T) {
	cases := map[string]struct {
		status    string
		untracked bool
	}{
		"??": {"untracked", true},
		" M": {"modified", false},
		"M ": {"modified", false},
		"A ": {"added", false},
		" D": {"deleted", false},
		"R ": {"renamed", false},
		"UU": {"conflicted", false},
		"AA": {"conflicted", false},
	}
	for code, want := range cases {
		status, untracked := statusName(code)
		if status != want.status || untracked != want.untracked {
			t.Fatalf("statusName(%q) = %q, %v; want %+v", code, status, untracked, want)
		}
	}
}

func TestChangeListCommitAndRevert(t *testing.T) {
	repo := initRepository(t)
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("hello\nworld\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "new.txt"), []byte("one\ntwo\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "staged.txt"), []byte("staged\n"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "add", "staged.txt")

	changes, err := ChangeList(t.Context(), repo)
	if err != nil {
		t.Fatal(err)
	}
	byFile := make(map[string]Change)
	for _, change := range changes {
		byFile[change.File] = change
	}
	if got := byFile["README.md"]; got.Status != "modified" || got.Additions != 1 || got.Deletions != 0 || !strings.Contains(got.Patch, "+world") {
		t.Fatalf("README change = %+v", got)
	}
	if got := byFile["new.txt"]; got.Status != "untracked" || !got.Untracked || got.Additions != 2 || !strings.Contains(got.Patch, "+one") {
		t.Fatalf("new.txt change = %+v", got)
	}
	if got := byFile["staged.txt"]; got.Status != "added" || got.Additions != 1 {
		t.Fatalf("staged.txt change = %+v", got)
	}

	if err := RevertFile(t.Context(), repo, "README.md", false); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(repo, "README.md")); err != nil || string(data) != "hello\n" {
		t.Fatalf("README after revert = %q, %v", data, err)
	}
	if err := RevertFile(t.Context(), repo, "new.txt", true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(repo, "new.txt")); !os.IsNotExist(err) {
		t.Fatalf("new.txt still exists: %v", err)
	}

	hash, err := CommitAll(t.Context(), repo, "add staged file")
	if err != nil || hash == "" {
		t.Fatalf("CommitAll() = %q, %v", hash, err)
	}
	changes, err = ChangeList(t.Context(), repo)
	if err != nil || len(changes) != 0 {
		t.Fatalf("changes after commit = %+v, %v", changes, err)
	}
}
