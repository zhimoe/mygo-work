package git

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestListFilesHonorsGitignore(t *testing.T) {
	repo := initRepository(t)
	writeFile(t, filepath.Join(repo, "tracked.txt"), "tracked\n")
	writeFile(t, filepath.Join(repo, "sub", "untracked.txt"), "untracked\n")
	writeFile(t, filepath.Join(repo, "ignored.txt"), "ignored\n")
	writeFile(t, filepath.Join(repo, ".gitignore"), "ignored.txt\n")
	files, err := ListFiles(t.Context(), repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"README.md", "tracked.txt", "sub/untracked.txt"} {
		if !slices.Contains(files, want) {
			t.Fatalf("ListFiles() = %v, missing %q", files, want)
		}
	}
	if slices.Contains(files, "ignored.txt") {
		t.Fatalf("ListFiles() included an ignored file: %v", files)
	}
}

func TestListFilesFromSubdirectory(t *testing.T) {
	repo := initRepository(t)
	writeFile(t, filepath.Join(repo, "sub", "a.txt"), "a\n")
	writeFile(t, filepath.Join(repo, "root.txt"), "root\n")
	files, err := ListFiles(t.Context(), filepath.Join(repo, "sub"))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(files, []string{"a.txt"}) {
		t.Fatalf("ListFiles(sub) = %v", files)
	}
}

func TestListFilesWithoutGit(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.txt"), "a\n")
	writeFile(t, filepath.Join(dir, "sub", "b.txt"), "b\n")
	writeFile(t, filepath.Join(dir, "node_modules", "dep.js"), "x\n")
	writeFile(t, filepath.Join(dir, ".hidden", "secret.txt"), "x\n")
	files, err := ListFiles(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(files, []string{"a.txt", "sub/b.txt"}) {
		t.Fatalf("ListFiles() = %v", files)
	}
}
