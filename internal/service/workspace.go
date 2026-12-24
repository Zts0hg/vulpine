package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/Zts0hg/vulpine/internal/processtree"
)

/* gitEnv isolates repository selection, index and per-command Git configuration. */
func gitEnv() []string {
	env := make([]string, 0)
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if !strings.HasPrefix(strings.ToUpper(key), "GIT_") {
			env = append(env, entry)
		}
	}
	return env
}

/* git runs one bounded workspace command. */
func git(dir string, args ...string) (string, error) {
	return gitContext(context.Background(), dir, args...)
}

/* gitOutput keeps a bounded metadata response until Wait has completed. */
type gitOutput struct {
	data strings.Builder
}

/* Write fails closed on oversized output so a partial revision can never be used. */
func (out *gitOutput) Write(p []byte) (int, error) {
	if len(p) > (1<<20)-out.data.Len() {
		return 0, errors.New("Git output exceeds 1 MiB")
	}
	return out.data.Write(p)
}

/*
gitContext owns the full tree, including post-checkout hooks. WaitDelay also
bounds pipe draining if the Git leader exits before its descendants.
*/
func gitContext(ctx context.Context, dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	var out gitOutput
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = gitEnv()
	cmd.Stdout = &out
	cmd.WaitDelay = time.Second
	tree, err := processtree.Start(cmd)
	if err != nil {
		return "", err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	const cleanup = 2 * time.Second
	select {
	case err = <-done:
		if err = errors.Join(err, tree.Close(cleanup), ctx.Err()); err != nil {
			return "", err
		}
		return strings.TrimSpace(out.data.String()), nil
	case <-ctx.Done():
		cause := errors.Join(ctx.Err(), tree.Signal(false))
		select {
		case err = <-done:
			return "", errors.Join(cause, err, tree.Close(cleanup))
		case <-time.After(100 * time.Millisecond):
		}
		cause = errors.Join(cause, tree.Close(cleanup))
		select {
		case err = <-done:
			return "", errors.Join(cause, err)
		case <-time.After(cleanup):
			return "", errors.Join(cause, errors.New("Git process was not reaped in time"))
		}
	}
}

/*
CanonicalProjectRoot resolves the configured checkout before Git and project
resources use it. Cleaning first could discard a symlink followed by "..".
*/
func CanonicalProjectRoot(root string) (string, error) {
	if !filepath.IsAbs(root) {
		return "", fmt.Errorf("project root must be absolute")
	}
	return filepath.EvalSymlinks(root)
}

/* MatchesRoot also accepts sessions persisted with the original host.json spelling. */
func (p Project) MatchesRoot(saved string) bool {
	return sameDirectory(p.Root, saved)
}

/* Only the filesystem can distinguish spelling aliases from separate checkouts. */
func sameDirectory(a, b string) bool {
	if !filepath.IsAbs(a) || !filepath.IsAbs(b) {
		return false
	}
	current, err := os.Stat(a)
	if err != nil || !current.IsDir() {
		return false
	}
	previous, err := os.Stat(b)
	return err == nil && os.SameFile(current, previous)
}

/* ValidateProject checks the configured project before service startup. */
func ValidateProject(root string) error {
	_, err := projectIdentity(context.Background(), root)
	return err
}

/* The common directory identifies the repository. Each linked checkout has its own Git directory. */
type projectCheckout struct {
	common, gitDir, head, identity string
}

/*
projectIdentity reads the repository, checkout and committed HEAD in one
invocation. Git walks up from subdirectories, so only an empty worktree prefix
identifies the configured directory as the repository's worktree root.
*/
func projectIdentity(ctx context.Context, root string) (projectCheckout, error) {
	if !filepath.IsAbs(root) {
		return projectCheckout{}, fmt.Errorf("project root must be absolute")
	}
	info, err := gitContext(ctx, root, "rev-parse", "--is-inside-work-tree", "--show-prefix", "--path-format=absolute", "--git-common-dir", "--absolute-git-dir", "--verify", "HEAD^{commit}")
	if err != nil {
		return projectCheckout{}, fmt.Errorf("project requires a Git worktree with a committed HEAD: %w", err)
	}
	fields := strings.Split(info, "\n")
	if len(fields) != 5 || fields[0] != "true" || fields[1] != "" || !filepath.IsAbs(fields[2]) || !filepath.IsAbs(fields[3]) || fields[4] == "" {
		return projectCheckout{}, fmt.Errorf("project must be a Git worktree root with a committed HEAD")
	}
	// Both paths can be reused when Git removes and recreates a linked checkout.
	rootID, err := directoryIdentity(root)
	if err != nil {
		return projectCheckout{}, err
	}
	gitID, err := directoryIdentity(fields[3])
	if err != nil {
		return projectCheckout{}, err
	}
	return projectCheckout{common: fields[2], gitDir: fields[3], head: fields[4], identity: rootID + "/" + gitID}, nil
}

/* create prepares a worktree without exposing it to other state commits. */
func (s *store) create(ctx context.Context, m Message, name string) (*Session, error) {
	root, e := CanonicalProjectRoot(s.cfg.Projects[m.Project].Root)
	if e != nil {
		return nil, e
	}
	project, e := projectIdentity(ctx, root)
	if e != nil {
		return nil, e
	}
	id := newID()
	r := &Session{ID: id, Name: name, Project: m.Project, Root: root, ProjectGitDir: project.gitDir, ProjectIdentity: project.identity, Chat: m.Chat, Group: m.Group, Owner: m.User, Control: "remote", Branch: "vulpine/" + id, Dir: filepath.Join(s.dir, "worktrees", id)}
	if e = os.MkdirAll(filepath.Dir(r.Dir), 0700); e != nil {
		return nil, e
	}
	if _, e = os.Lstat(r.Dir); !os.IsNotExist(e) {
		return nil, fmt.Errorf("occupied worktree %s", id)
	}
	marker := filepath.Join(s.dir, "creating-"+id)
	if e = os.WriteFile(marker, []byte(project.head), 0600); e != nil {
		return nil, e
	}
	if _, e = gitContext(ctx, root, "worktree", "add", "--quiet", "-b", r.Branch, r.Dir, project.head); e != nil {
		return nil, e
	}
	_, task, ok := s.inspectWorkspace(ctx, r)
	if !ok {
		return nil, fmt.Errorf("cannot verify the new session worktree")
	}
	r.TaskIdentity = task.identity
	if initialize := s.cfg.InitializeSession; initialize != nil {
		r.RuntimeID, e = initialize(r.Dir, filepath.Join(s.dir, "runtime", id))
		if e != nil {
			return nil, e
		}
		if r.RuntimeID == "" {
			return nil, fmt.Errorf("missing service runtime identity")
		}
	}
	return r, nil
}

/* valid requires both bindings. Only creation and recovery may establish them. */
func (s *store) valid(ctx context.Context, r *Session) bool {
	if r.ProjectIdentity == "" || r.ProjectGitDir == "" || r.TaskIdentity == "" {
		return false
	}
	_, _, ok := s.inspectWorkspace(ctx, r)
	return ok
}

/* recoverWorkspace binds older sessions once, after checking all their existing evidence. */
func (s *store) recoverWorkspace(r *Session) {
	if r.ProjectIdentity != "" && r.TaskIdentity != "" {
		return
	}
	source, task, ok := s.inspectWorkspace(context.Background(), r)
	if !ok {
		return
	}
	if r.ProjectIdentity == "" {
		r.ProjectGitDir = source.gitDir
		r.ProjectIdentity = source.identity
	}
	if r.TaskIdentity == "" {
		r.TaskIdentity = task.identity
	}
}

/*
inspectWorkspace verifies both checkouts. A fresh worktree can have the same
path, branch and common repository but none of the original uncommitted edits.
*/
func (s *store) inspectWorkspace(ctx context.Context, r *Session) (source, task projectCheckout, ok bool) {
	project := s.cfg.Projects[r.Project]
	if !project.MatchesRoot(r.Root) || r.Dir != filepath.Join(s.dir, "worktrees", r.ID) {
		return source, task, false
	}
	st, err := os.Lstat(r.Dir)
	if err != nil || !st.IsDir() {
		return source, task, false
	}
	branch, err := gitContext(ctx, r.Dir, "symbolic-ref", "--short", "HEAD")
	if err != nil || branch != r.Branch {
		return source, task, false
	}
	source, err = projectIdentity(ctx, project.Root)
	if err != nil || r.ProjectIdentity != "" && source.identity != r.ProjectIdentity {
		return source, task, false
	}
	if r.ProjectGitDir != "" && !sameDirectory(source.gitDir, r.ProjectGitDir) {
		return source, task, false
	}
	task, err = projectIdentity(ctx, r.Dir)
	if err != nil || r.TaskIdentity != "" && task.identity != r.TaskIdentity {
		return source, task, false
	}
	return source, task, sameDirectory(source.common, task.common) && !sameDirectory(source.gitDir, task.gitDir)
}
