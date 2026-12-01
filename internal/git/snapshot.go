package git

import (
	"context"
	"errors"
	"os"
)

// Snapshot records the work tree, including untracked files, as a commit
// without touching the real index or working tree. The commit is kept alive by
// ref, which callers remove when they prune old snapshots.
func Snapshot(ctx context.Context, dir, ref string) (string, error) {
	top, err := TopLevel(ctx, dir)
	if err != nil {
		return "", err
	}
	if _, err := run(ctx, top, "rev-parse", "--verify", "HEAD"); err != nil {
		return "", errors.New("this repository has no commits yet")
	}
	index, err := os.CreateTemp("", "mygo-work-index-")
	if err != nil {
		return "", err
	}
	indexPath := index.Name()
	index.Close()
	// Git writes the index itself; an empty file would be a valid empty index
	// as well, but removing it keeps the read-tree behavior unambiguous.
	os.Remove(indexPath)
	defer os.Remove(indexPath)
	env := []string{
		"GIT_INDEX_FILE=" + indexPath,
		"GIT_AUTHOR_NAME=MyGo Work",
		"GIT_AUTHOR_EMAIL=mygo-work@localhost",
		"GIT_COMMITTER_NAME=MyGo Work",
		"GIT_COMMITTER_EMAIL=mygo-work@localhost",
	}
	if _, err := runEnv(ctx, top, env, "read-tree", "HEAD"); err != nil {
		return "", err
	}
	if _, err := runEnv(ctx, top, env, "add", "-A", "."); err != nil {
		return "", err
	}
	tree, err := runEnv(ctx, top, env, "write-tree")
	if err != nil {
		return "", err
	}
	commit, err := runEnv(ctx, top, env, "commit-tree", tree, "-p", "HEAD", "-m", "mygo-work checkpoint")
	if err != nil {
		return "", err
	}
	if _, err := run(ctx, top, "update-ref", ref, commit); err != nil {
		return "", err
	}
	return commit, nil
}

// RestoreSnapshot brings tracked files back to the snapshot. Files created
// after the snapshot stay on disk; opening them is the user's choice.
func RestoreSnapshot(ctx context.Context, dir, commit string) error {
	top, err := TopLevel(ctx, dir)
	if err != nil {
		return err
	}
	if _, err := run(ctx, top, "cat-file", "-e", commit+"^{commit}"); err != nil {
		return errors.New("checkpoint is no longer available")
	}
	_, err = run(ctx, top, "restore", "--source="+commit, "--worktree", "--", ".")
	return err
}

// DeleteSnapshotRef removes the reference that keeps a snapshot alive.
func DeleteSnapshotRef(ctx context.Context, dir, ref string) error {
	if ref == "" {
		return nil
	}
	top, err := TopLevel(ctx, dir)
	if err != nil {
		return err
	}
	_, err = run(ctx, top, "update-ref", "-d", ref)
	return err
}
