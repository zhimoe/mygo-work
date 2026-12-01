package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestSnapshotAndRestore(t *testing.T) {
	repo := initRepository(t)
	ref := "refs/mygo/checkpoints/test/1"
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("modified\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "new.txt"), []byte("new\n"), 0600); err != nil {
		t.Fatal(err)
	}
	sha, err := Snapshot(t.Context(), repo, ref)
	if err != nil || sha == "" {
		t.Fatalf("Snapshot() = %q, %v", sha, err)
	}
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("later\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(repo, "new.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "later.txt"), []byte("kept\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := RestoreSnapshot(t.Context(), repo, sha); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(repo, "README.md")); err != nil || string(data) != "modified\n" {
		t.Fatalf("README after restore = %q, %v", data, err)
	}
	if data, err := os.ReadFile(filepath.Join(repo, "new.txt")); err != nil || string(data) != "new\n" {
		t.Fatalf("new.txt after restore = %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(repo, "later.txt")); err != nil {
		t.Fatalf("later file should stay on disk: %v", err)
	}
	if err := DeleteSnapshotRef(t.Context(), repo, ref); err != nil {
		t.Fatal(err)
	}
}

func TestSnapshotWithoutCommits(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is unavailable")
	}
	dir := t.TempDir()
	cmd := exec.Command("git", "-C", dir, "init", "-q")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	if _, err := Snapshot(t.Context(), dir, "refs/mygo/checkpoints/test/none"); err == nil {
		t.Fatal("Snapshot succeeded in a repository without commits")
	}
}
