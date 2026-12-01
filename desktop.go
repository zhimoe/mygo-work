package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"mygo-work/internal/agent"
	"mygo-work/internal/checkpoint"
	"mygo-work/internal/git"
	"mygo-work/internal/localfile"
	"mygo-work/internal/opencode"
	"mygo-work/internal/workspace"
)

type Desktop struct {
	folders     *workspace.Store
	code        *opencode.Process
	runtimes    map[string]agent.Runtime
	prefs       *preferences
	checkpoints *checkpoint.Store

	windowMu    sync.Mutex
	window      *mygo.Window
	pendingOpen *notifyRef
}

func (d *Desktop) runtime(directory string) (agent.Runtime, error) {
	folder, err := d.folders.Get(directory)
	if err != nil {
		return nil, err
	}
	runtime := d.runtimes[cmp.Or(folder.Runtime, openCodeID)]
	if runtime == nil {
		return nil, errors.New("agent runtime unavailable for this workspace")
	}
	return runtime, nil
}

func (d *Desktop) Workspaces() []workspace.Folder { return d.folders.List() }

// defaultRuntime prefers Pi for new workspaces and falls back to the bundled
// OpenCode when Pi is not installed or cannot start.
func (d *Desktop) defaultRuntime(ctx context.Context) string {
	if d.PiAvailable(ctx) {
		return piID
	}
	return openCodeID
}

func (d *Desktop) PickWorkspace(ctx context.Context) (*workspace.Folder, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: mygo.CallerWindow(ctx), Title: d.nativeLabel("添加工作区", "Add workspace"), ButtonLabel: d.nativeLabel("使用此文件夹", "Use Folder"),
		Directory: true, CreateDirectories: true,
	})
	if err != nil || len(paths) == 0 {
		return nil, err
	}
	folder, err := d.folders.Add(paths[0], d.defaultRuntime(ctx))
	return &folder, err
}

func (d *Desktop) RenameWorkspace(dir, name string) error { return d.folders.Rename(dir, name) }
func (d *Desktop) RemoveWorkspace(dir string) error       { return d.folders.Remove(dir) }

// WorkspaceStatus describes the git state of a workspace for the sidebar and
// workspace actions. Folders outside git report Git: false instead of an
// error.
type WorkspaceStatus struct {
	Git     bool   `json:"git"`
	Branch  string `json:"branch"`
	Changes int    `json:"changes"`
}

func (d *Desktop) WorkspaceStatus(ctx context.Context, directory string) (WorkspaceStatus, error) {
	if _, err := d.folders.Get(directory); err != nil {
		return WorkspaceStatus{}, err
	}
	branch, err := git.Branch(ctx, directory)
	if err != nil {
		return WorkspaceStatus{}, nil
	}
	changes, err := git.DirtyCount(ctx, directory)
	if err != nil {
		return WorkspaceStatus{Git: true, Branch: branch}, err
	}
	return WorkspaceStatus{Git: true, Branch: branch, Changes: changes}, nil
}

// NewWorktreeTask creates a git worktree on a new branch and registers it as a
// workspace so a task can run without touching the parent checkout.
func (d *Desktop) NewWorktreeTask(ctx context.Context, directory, name string) (*workspace.Folder, error) {
	parent, err := d.folders.Get(directory)
	if err != nil {
		return nil, err
	}
	repo, err := git.TopLevel(ctx, parent.Directory)
	if err != nil {
		return nil, errors.New("worktrees need a git repository")
	}
	if err := git.RequireCommits(ctx, repo); err != nil {
		return nil, err
	}
	slug := git.Slug(name)
	branch, err := git.UniqueBranch(ctx, repo, "mygo-work/"+slug)
	if err != nil {
		return nil, err
	}
	path := git.UniquePath(filepath.Join(d.folders.Dir(), "worktrees", git.Slug(filepath.Base(repo))+"-"+slug))
	if err := git.AddWorktree(ctx, repo, path, branch); err != nil {
		return nil, err
	}
	created, err := d.folders.AddWorktree(path, cmp.Or(parent.Runtime, openCodeID), parent.Directory, branch)
	if err != nil {
		_ = git.RemoveWorktree(ctx, repo, path)
		return nil, err
	}
	return &created, nil
}

// RemoveWorktree deletes the working tree and unregisters it. The branch stays
// in the repository.
func (d *Desktop) RemoveWorktree(ctx context.Context, directory string) error {
	folder, err := d.folders.Get(directory)
	if err != nil {
		return err
	}
	if folder.WorktreeOf == "" {
		return errors.New("workspace is not a worktree")
	}
	repo, err := git.TopLevel(ctx, folder.WorktreeOf)
	if err != nil {
		return err
	}
	if err := git.RemoveWorktree(ctx, repo, folder.Directory); err != nil {
		return err
	}
	return d.folders.Remove(directory)
}

func (d *Desktop) PickAttachments(ctx context.Context, dir string) ([]agent.Attachment, error) {
	if _, err := d.folders.Get(dir); err != nil {
		return nil, err
	}
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: mygo.CallerWindow(ctx), Title: d.nativeLabel("添加附件", "Attach files"), ButtonLabel: d.nativeLabel("添加", "Attach"),
		DefaultPath: dir, Multiple: true,
	})
	if err != nil {
		return nil, err
	}
	items := make([]agent.Attachment, 0, len(paths))
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, errors.New("only regular files can be attached")
		}
		items = append(items, agent.Attachment{
			Name: filepath.Base(path), URI: localfile.URL(path),
		})
	}
	return items, nil
}

func (d *Desktop) Files(dir, path string) ([]workspace.Entry, error) {
	return d.folders.Files(dir, path)
}

func (d *Desktop) Preview(dir, path string) (workspace.Preview, error) {
	return d.folders.Preview(dir, path)
}

func (d *Desktop) SaveFile(dir, path, revision, text string, rows [][]string) error {
	return d.folders.SaveFile(dir, path, revision, text, rows)
}

func (d *Desktop) Reveal(dir, path string) error {
	real, err := d.folders.Resolve(dir, path)
	if err != nil {
		return err
	}
	mygo.Shell.ShowItemInFolder(real)
	return nil
}

func (d *Desktop) OpenLink(address string) error {
	u, err := url.ParseRequestURI(address)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return errors.New("unsupported link")
	}
	return mygo.Shell.OpenExternal(u.String())
}

func (d *Desktop) Version(ctx context.Context, directory string) (string, error) {
	if directory == "" {
		return d.runtimes[openCodeID].Version(ctx)
	}
	runtime, err := d.runtime(directory)
	if err != nil {
		return "", err
	}
	return runtime.Version(ctx)
}

func (d *Desktop) Platform() string { return runtime.GOOS }

func (d *Desktop) PiAvailable(ctx context.Context) bool {
	runtime := d.runtimes[piID]
	if runtime == nil {
		return false
	}
	_, err := runtime.Version(ctx)
	return err == nil
}

func (d *Desktop) SetWorkspaceRuntime(ctx context.Context, directory, id string) error {
	runtime := d.runtimes[id]
	if runtime == nil {
		return errors.New("unknown coding engine")
	}
	if _, err := runtime.Version(ctx); err != nil {
		return err
	}
	return d.folders.SetRuntime(directory, id)
}

func (d *Desktop) Sessions(ctx context.Context, dir string, archived bool, search string) ([]agent.Session, error) {
	r, err := d.runtime(dir)
	if err != nil {
		return nil, err
	}
	return r.Sessions(ctx, dir, archived, search)
}

func (d *Desktop) Create(ctx context.Context, dir string, prompt agent.Prompt) (agent.Session, error) {
	r, err := d.runtime(dir)
	if err != nil {
		return agent.Session{}, err
	}
	return r.Create(ctx, dir, prompt)
}

func (d *Desktop) Update(ctx context.Context, dir, id string, patch agent.SessionPatch) error {
	r, err := d.runtime(dir)
	if err != nil {
		return err
	}
	return r.Update(ctx, id, patch)
}

func (d *Desktop) Delete(ctx context.Context, dir, id string) error {
	r, err := d.runtime(dir)
	if err != nil {
		return err
	}
	if err := r.Delete(ctx, id); err != nil {
		return err
	}
	d.removeCheckpoints(ctx, dir, id)
	return nil
}

func (d *Desktop) removeCheckpoints(ctx context.Context, directory, session string) {
	if d.checkpoints == nil || session == "" {
		return
	}
	removed, err := d.checkpoints.Delete(directory, session)
	if err != nil {
		log.Printf("checkpoint %s: %v", session, err)
		return
	}
	folder, err := d.folders.Get(directory)
	if err != nil {
		return
	}
	for _, item := range removed {
		_ = git.DeleteSnapshotRef(context.WithoutCancel(ctx), folder.Directory, item.Ref)
	}
}

func (d *Desktop) Options(ctx context.Context, dir string) (agent.Options, error) {
	r, err := d.runtime(dir)
	if err != nil {
		return agent.Options{}, err
	}
	return r.Options(ctx, dir)
}

func (d *Desktop) History(ctx context.Context, dir, id, cursor string) (agent.History, error) {
	r, err := d.runtime(dir)
	if err != nil {
		return agent.History{}, err
	}
	return r.History(ctx, id, cursor)
}

func (d *Desktop) Active(ctx context.Context, dir string) ([]string, error) {
	r, err := d.runtime(dir)
	if err != nil {
		return nil, err
	}
	return r.Active(ctx)
}

func (d *Desktop) Prompt(ctx context.Context, dir, id string, prompt agent.Prompt) error {
	if strings.TrimSpace(prompt.Text) == "" && len(prompt.Files) == 0 && len(prompt.Skills) == 0 {
		return errors.New("enter a task or add an attachment")
	}
	d.saveCheckpoint(ctx, dir, id, prompt.Text)
	r, err := d.runtime(dir)
	if err != nil {
		return err
	}
	return r.Prompt(ctx, id, prompt)
}

func (d *Desktop) Interrupt(ctx context.Context, dir, id string) error {
	r, err := d.runtime(dir)
	if err != nil {
		return err
	}
	return r.Interrupt(ctx, id)
}

func (d *Desktop) Interactions(ctx context.Context, dir, id string) (agent.Interactions, error) {
	r, err := d.runtime(dir)
	if err != nil {
		return agent.Interactions{}, err
	}
	return r.Interactions(ctx, id)
}

func (d *Desktop) Decide(ctx context.Context, dir, id, request, decision string) error {
	r, err := d.runtime(dir)
	if err != nil {
		return err
	}
	return r.Decide(ctx, id, request, decision)
}

func (d *Desktop) Answer(ctx context.Context, dir, id, form string, answer map[string]any) error {
	r, err := d.runtime(dir)
	if err != nil {
		return err
	}
	return r.Answer(ctx, id, form, answer)
}

// ChangeSet lists what a task changed. Git workspaces report every uncommitted
// change, including work done outside the agent; other folders fall back to the
// engine's session diff.
type ChangeSet struct {
	Git     bool         `json:"git"`
	Branch  string       `json:"branch"`
	Changes []agent.Diff `json:"changes"`
}

func (d *Desktop) Changes(ctx context.Context, dir, id string) (ChangeSet, error) {
	if _, err := d.folders.Get(dir); err != nil {
		return ChangeSet{}, err
	}
	changes, err := git.ChangeList(ctx, dir)
	if err == nil {
		out := make([]agent.Diff, 0, len(changes))
		for _, change := range changes {
			out = append(out, agent.Diff{
				File: change.File, Status: change.Status, Additions: change.Additions,
				Deletions: change.Deletions, Patch: change.Patch,
			})
		}
		branch, _ := git.Branch(ctx, dir)
		return ChangeSet{Git: true, Branch: branch, Changes: out}, nil
	}
	if !errors.Is(err, git.ErrNotRepository) {
		return ChangeSet{}, err
	}
	if id == "" {
		return ChangeSet{}, nil
	}
	r, err := d.runtime(dir)
	if err != nil {
		return ChangeSet{}, err
	}
	diffs, err := r.Diffs(ctx, id)
	return ChangeSet{Changes: diffs}, err
}

// Commit stages and commits every change in a git workspace.
func (d *Desktop) Commit(ctx context.Context, dir, message string) (string, error) {
	if _, err := d.folders.Get(dir); err != nil {
		return "", err
	}
	return git.CommitAll(ctx, dir, message)
}

// RevertFile discards the uncommitted changes of one file.
func (d *Desktop) RevertFile(ctx context.Context, dir, file string, untracked bool) error {
	if _, err := d.folders.Get(dir); err != nil {
		return err
	}
	return git.RevertFile(ctx, dir, file, untracked)
}

// CreatePR pushes the branch and opens a pull request with the GitHub CLI.
func (d *Desktop) CreatePR(ctx context.Context, dir, title, body string) (string, error) {
	if _, err := d.folders.Get(dir); err != nil {
		return "", err
	}
	return git.CreatePullRequest(ctx, dir, title, body)
}

// Checkpoints lists the snapshots saved before tasks in a session, newest
// first.
func (d *Desktop) Checkpoints(ctx context.Context, dir, session string) ([]checkpoint.Checkpoint, error) {
	if _, err := d.folders.Get(dir); err != nil {
		return nil, err
	}
	if d.checkpoints == nil || session == "" {
		return nil, nil
	}
	return d.checkpoints.List(dir, session), nil
}

// RestoreCheckpoint sets tracked files back to a snapshot. A snapshot of the
// current state is taken first so the restore itself can be undone.
func (d *Desktop) RestoreCheckpoint(ctx context.Context, dir, session, id string) error {
	folder, err := d.folders.Get(dir)
	if err != nil {
		return err
	}
	if d.checkpoints == nil || session == "" {
		return errors.New("checkpoints are unavailable")
	}
	snapshot, ok := d.checkpoints.Get(dir, session, id)
	if !ok {
		return errors.New("checkpoint not found")
	}
	d.saveCheckpoint(ctx, dir, session, "Before restoring a checkpoint")
	return git.RestoreSnapshot(ctx, folder.Directory, snapshot.SHA)
}

// saveCheckpoint is best effort: a task still runs when git is unavailable or
// the snapshot fails.
func (d *Desktop) saveCheckpoint(ctx context.Context, directory, session, prompt string) {
	if d.checkpoints == nil || session == "" {
		return
	}
	folder, err := d.folders.Get(directory)
	if err != nil {
		return
	}
	if _, err := git.TopLevel(ctx, folder.Directory); err != nil {
		return
	}
	if err := git.RequireCommits(ctx, folder.Directory); err != nil {
		return
	}
	now := time.Now()
	ref := fmt.Sprintf("refs/mygo/checkpoints/%s/%d", checkpoint.Token(directory, session), now.UnixNano())
	sha, err := git.Snapshot(ctx, folder.Directory, ref)
	if err != nil {
		log.Printf("checkpoint %s: %v", session, err)
		return
	}
	entry := checkpoint.Checkpoint{
		ID: strconv.FormatInt(now.UnixNano(), 10), SHA: sha, Ref: ref, At: now.UnixMilli(),
		Prompt: checkpointPreview(prompt),
	}
	pruned, err := d.checkpoints.Add(directory, session, entry)
	if err != nil {
		log.Printf("checkpoint %s: %v", session, err)
		return
	}
	for _, old := range pruned {
		_ = git.DeleteSnapshotRef(context.WithoutCancel(ctx), folder.Directory, old.Ref)
	}
}

func checkpointPreview(prompt string) string {
	prompt = strings.Join(strings.Fields(prompt), " ")
	runes := []rune(prompt)
	if len(runes) > 160 {
		return string(runes[:160]) + "…"
	}
	return prompt
}

func (d *Desktop) Catalog(ctx context.Context, dir string) (opencode.Catalog, error) {
	if _, err := d.folders.Get(dir); err != nil {
		return opencode.Catalog{}, err
	}
	return d.code.Catalog(ctx, dir)
}

func (d *Desktop) Integrations(ctx context.Context, dir string) ([]opencode.Provider, error) {
	if _, err := d.folders.Get(dir); err != nil {
		return nil, err
	}
	return d.code.Integrations(ctx, dir)
}

func (d *Desktop) SaveKey(ctx context.Context, integration, key string) error {
	return d.code.SaveKey(ctx, integration, key)
}

func (d *Desktop) AddMCP(ctx context.Context, dir, name, address string) error {
	if _, err := d.folders.Get(dir); err != nil {
		return err
	}
	return d.code.AddMCP(ctx, dir, name, address)
}

func (d *Desktop) ConfigureMCP(ctx context.Context, dir, name, action string) error {
	if _, err := d.folders.Get(dir); err != nil {
		return err
	}
	return d.code.ConfigureMCP(ctx, dir, name, action)
}
