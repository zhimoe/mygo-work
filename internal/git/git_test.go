package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(cmd.Environ(), "GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func initRepository(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is unavailable")
	}
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.email", "test@example.com")
	runGit(t, dir, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("hello\n"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-q", "-m", "initial")
	return dir
}

func TestAddAndRemoveWorktree(t *testing.T) {
	repo := initRepository(t)
	path := filepath.Join(t.TempDir(), "worktree")
	branch := "mygo-work/refactor-login"
	if err := AddWorktree(t.Context(), repo, path, branch); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = RemoveWorktree(context.Background(), repo, path) })

	data, err := os.ReadFile(filepath.Join(path, "README.md"))
	if err != nil || string(data) != "hello\n" {
		t.Fatalf("worktree file = %q, %v", data, err)
	}
	gotBranch, err := Branch(t.Context(), path)
	if err != nil || gotBranch != branch {
		t.Fatalf("Branch() = %q, %v; want %q", gotBranch, err, branch)
	}
	changes, err := DirtyCount(t.Context(), path)
	if err != nil || changes != 0 {
		t.Fatalf("Changes() = %d, %v; want 0", changes, err)
	}
	if err := os.WriteFile(filepath.Join(path, "README.md"), []byte("changed\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if changes, err = DirtyCount(t.Context(), path); err != nil || changes != 1 {
		t.Fatalf("Changes() after edit = %d, %v; want 1", changes, err)
	}
	top, err := TopLevel(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	wantTree, _ := filepath.EvalSymlinks(path)
	gotTree, _ := filepath.EvalSymlinks(top)
	if gotTree != wantTree {
		t.Fatalf("TopLevel() = %q, want %q", gotTree, wantTree)
	}
	if err := RemoveWorktree(t.Context(), repo, path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("worktree still exists after remove: %v", err)
	}
}

func TestUniqueBranchAndPath(t *testing.T) {
	repo := initRepository(t)
	first, err := UniqueBranch(t.Context(), repo, "mygo-work/task")
	if err != nil || first != "mygo-work/task" {
		t.Fatalf("UniqueBranch() = %q, %v", first, err)
	}
	path := filepath.Join(t.TempDir(), "tree")
	if err := AddWorktree(t.Context(), repo, path, first); err != nil {
		t.Fatal(err)
	}
	second, err := UniqueBranch(t.Context(), repo, "mygo-work/task")
	if err != nil || second != "mygo-work/task-2" {
		t.Fatalf("second UniqueBranch() = %q, %v", second, err)
	}
	if got := UniquePath(path); got != path+"-2" {
		t.Fatalf("UniquePath() = %q, want %q", got, path+"-2")
	}
}

func TestSlug(t *testing.T) {
	cases := map[string]string{
		"Refactor login flow": "refactor-login-flow",
		"  登录 / Login  ":      "登录-login",
		"!!!/??":              "task",
		"a":                   "a",
	}
	for input, want := range cases {
		if got := Slug(input); got != want {
			t.Fatalf("Slug(%q) = %q, want %q", input, got, want)
		}
	}
	long := Slug(strings.Repeat("a", 60))
	if len([]rune(long)) != 40 {
		t.Fatalf("long slug length = %d, want 40", len([]rune(long)))
	}
}
