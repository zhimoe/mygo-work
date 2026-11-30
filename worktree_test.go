package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"mygo-work/internal/workspace"
)

func gitRepository(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is unavailable")
	}
	repo := filepath.Join(t.TempDir(), "Project")
	if err := os.MkdirAll(repo, 0700); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
		cmd.Env = append(cmd.Environ(), "GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	run("config", "user.email", "test@example.com")
	run("config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("hello\n"), 0600); err != nil {
		t.Fatal(err)
	}
	run("add", ".")
	run("commit", "-q", "-m", "initial")
	return repo
}

func TestNewAndRemoveWorktreeTask(t *testing.T) {
	repo := gitRepository(t)
	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	parent, err := store.Add(repo, openCodeID)
	if err != nil {
		t.Fatal(err)
	}
	d := &Desktop{folders: store}
	created, err := d.NewWorktreeTask(t.Context(), parent.Directory, "Refactor login")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.RemoveWorktree(context.Background(), created.Directory) })
	if created.WorktreeOf != parent.Directory {
		t.Fatalf("WorktreeOf = %q, want %q", created.WorktreeOf, parent.Directory)
	}
	if !strings.HasPrefix(created.Branch, "mygo-work/refactor-login") {
		t.Fatalf("Branch = %q", created.Branch)
	}
	if created.Runtime != openCodeID {
		t.Fatalf("Runtime = %q", created.Runtime)
	}
	if data, err := os.ReadFile(filepath.Join(created.Directory, "README.md")); err != nil || string(data) != "hello\n" {
		t.Fatalf("worktree README = %q, %v", data, err)
	}
	status, err := d.WorkspaceStatus(t.Context(), created.Directory)
	if err != nil {
		t.Fatal(err)
	}
	if !status.Git || status.Branch != created.Branch || status.Changes != 0 {
		t.Fatalf("WorkspaceStatus() = %+v", status)
	}
	if err := os.WriteFile(filepath.Join(created.Directory, "task.txt"), []byte("work\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if status, err = d.WorkspaceStatus(t.Context(), created.Directory); err != nil || status.Changes != 1 {
		t.Fatalf("WorkspaceStatus() after edit = %+v, %v", status, err)
	}
	if err := d.RemoveWorktree(t.Context(), created.Directory); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(created.Directory); !os.IsNotExist(err) {
		t.Fatalf("worktree still exists: %v", err)
	}
	if folders := store.List(); len(folders) != 1 || folders[0].Directory != parent.Directory {
		t.Fatalf("workspaces after remove = %+v", folders)
	}
}

func TestWorkspaceStatusOutsideGit(t *testing.T) {
	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	folder, err := store.Add(t.TempDir(), openCodeID)
	if err != nil {
		t.Fatal(err)
	}
	d := &Desktop{folders: store}
	status, err := d.WorkspaceStatus(t.Context(), folder.Directory)
	if err != nil {
		t.Fatal(err)
	}
	if status.Git {
		t.Fatalf("WorkspaceStatus() reports git for a plain folder: %+v", status)
	}
	if _, err := d.NewWorktreeTask(t.Context(), folder.Directory, "task"); err == nil {
		t.Fatal("NewWorktreeTask succeeded outside a repository")
	}
}
