package service

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"
)

/* TestServicePublishedHistory binds even an unused checkout and refuses partial creation. */
func TestServicePublishedHistory(t *testing.T) {
	s := testState(t)
	s.cfg.InitializeSession = func(workDir, storage string) (string, error) {
		if storage != filepath.Join(s.dir, "runtime", filepath.Base(workDir)) {
			t.Fatal("wrong storage", workDir, storage)
		}
		return "initial-runtime", nil
	}
	initial := s.route(inbound("new", "first"))
	if initial.Session == "" || s.Sessions[initial.Session].RuntimeID != "initial-runtime" {
		t.Fatal("no identity", initial)
	}
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	restored, err := openStore(s.dir, s.cfg)
	if err != nil || restored.Sessions[initial.Session].RuntimeID != "initial-runtime" {
		t.Fatal("lost runtime binding", err)
	}
	restored.cfg.InitializeSession = func(string, string) (string, error) { return "", os.ErrPermission }
	if failed := restored.route(inbound("new", "second")); failed.Session != "" || len(restored.Sessions) != 1 {
		t.Fatal("published a checkout without session storage", failed)
	}
}

/* TestRepoIsolatesCallerIndex simulates a Git hook using an alternate index. */
func TestRepoIsolatesCallerIndex(t *testing.T) {
	index := filepath.Join(t.TempDir(), "caller-index")
	t.Setenv("GIT_INDEX_FILE", index)
	root := repo(t)
	if _, err := os.Lstat(index); !os.IsNotExist(err) {
		t.Fatalf("fixture wrote the caller index: %v", err)
	}
	if files, err := git(root, "ls-files"); err != nil || files != "file" {
		t.Fatalf("wrong project index: %q, %v", files, err)
	}
}

/* TestRepoIsolatesCallerGitConfig keeps signing policies out of fixture commits. */
func TestRepoIsolatesCallerGitConfig(t *testing.T) {
	for _, source := range []string{"HOME", "XDG_CONFIG_HOME"} {
		t.Run(source, func(t *testing.T) {
			home, xdg := t.TempDir(), t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("XDG_CONFIG_HOME", xdg)
			config := filepath.Join(home, ".gitconfig")
			if source == "XDG_CONFIG_HOME" {
				config = filepath.Join(xdg, "git", "config")
				if err := os.Mkdir(filepath.Dir(config), 0700); err != nil {
					t.Fatal(err)
				}
			}
			const signing = "[commit]\n\tgpgSign = true\n[gpg]\n\tprogram = ./missing-fixture-signer\n"
			if err := os.WriteFile(config, []byte(signing), 0600); err != nil {
				t.Fatal(err)
			}
			root := repo(t)
			if os.Getenv("HOME") != home || os.Getenv("XDG_CONFIG_HOME") != xdg {
				t.Fatal("fixture changed the caller's configuration directories")
			}
			if got, err := git(root, "show", "HEAD:file"); err != nil || got != "original" {
				t.Fatalf("wrong fixture commit: %q, %v", got, err)
			}
		})
	}
}

/* TestWorkspacePreservesCaller protects files, refs, index and Git configuration. */
func TestWorkspacePreservesCaller(t *testing.T) {
	caller := repo(t)
	snapshot := func() map[string]string {
		t.Helper()
		files := make(map[string]string)
		err := filepath.WalkDir(caller, func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			data, err := os.ReadFile(path)
			files[path] = string(data)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return files
	}
	before := snapshot()
	dir := filepath.Join(caller, ".git")
	t.Setenv("GIT_DIR", dir)
	t.Setenv("GIT_COMMON_DIR", dir)
	t.Setenv("GIT_WORK_TREE", caller)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(dir, "index"))
	t.Setenv("GIT_OBJECT_DIRECTORY", filepath.Join(dir, "objects"))
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "core.worktree")
	t.Setenv("GIT_CONFIG_VALUE_0", caller)
	project := repo(t)
	s, err := openStore(t.TempDir(), Config{Projects: map[string]Project{"a": {Root: project}}})
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.create(t.Context(), inbound("task", "go"), "isolated")
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(r.Dir, "file")); err != nil || string(data) != "original" {
		t.Errorf("worktree did not use the project's commit: %q, %v", data, err)
	}
	if !maps.Equal(before, snapshot()) {
		t.Error("project fixture or worktree creation modified the calling repository")
	}
}

/* TestServiceProjectRootCase asks the filesystem whether the two spellings select one checkout. */
func TestServiceProjectRootCase(t *testing.T) {
	s := testState(t)
	root := s.cfg.Projects["a"].Root
	alias := filepath.Join(filepath.Dir(root), filepath.Base(root)+"A")
	if err := os.Rename(root, alias); err != nil {
		t.Fatal(err)
	}
	// Restore the test fixture's original location before TempDir cleanup.
	defer os.Rename(alias, root)
	other := alias[:len(alias)-1] + "a"
	s.cfg.Projects["a"] = Project{Root: alias}
	created := s.route(inbound("new", "case"))
	r := s.Sessions[created.Session]
	if r == nil {
		t.Fatal(created)
	}
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(other); os.IsNotExist(err) {
		if err := os.Mkdir(other, 0700); err != nil {
			t.Fatal(err)
		}
		defer os.Remove(other)
		if (Project{Root: other}).MatchesRoot(r.Root) {
			t.Fatal("accepted distinct directory")
		}
		return
	}
	if err := ValidateProject(other); err != nil {
		t.Fatal(err)
	}
	next, err := openStore(s.dir, Config{Projects: map[string]Project{"a": {Root: other}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := next.route(inbound("task", "continue")); got.Session != r.ID || got.Task == "" {
		t.Fatalf("rejected an equivalent project root: %+v", got)
	}
}

/* replaceTaskCheckout keeps the edited checkout and reuses its path and branch for a clean one. */
func replaceTaskCheckout(t *testing.T, r *Session) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(r.Dir, "draft"), []byte("local"), 0600); err != nil {
		t.Fatal(err)
	}
	kept := r.Dir + "-kept"
	if _, err := git(r.Root, "worktree", "move", r.Dir, kept); err != nil {
		t.Fatal(err)
	}
	if _, err := git(kept, "checkout", "--detach"); err != nil {
		t.Fatal(err)
	}
	if _, err := git(r.Root, "worktree", "add", "-q", r.Dir, r.Branch); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(kept, "draft")); err != nil || string(data) != "local" {
		t.Fatal("lost retained draft", err)
	}
	if _, err := os.Stat(filepath.Join(r.Dir, "draft")); !os.IsNotExist(err) {
		t.Fatal("expected a fresh checkout", err)
	}
}

/* TestServiceTaskCheckoutReplacement preserves the files that belong to a session across restart. */
func TestServiceTaskCheckoutReplacement(t *testing.T) {
	for _, scenario := range []string{"active", "archived", "legacy"} {
		t.Run(scenario, func(t *testing.T) {
			s := testState(t)
			r := s.Sessions[s.route(inbound("new", "feature")).Session]
			if r == nil {
				t.Fatal("no session")
			}
			if scenario == "archived" {
				s.route(inbound("archive", "feature"))
				if !r.Archived {
					t.Fatal("archive failed")
				}
			}
			if scenario == "legacy" {
				*r = Session{ID: r.ID, Name: r.Name, Project: r.Project, Chat: r.Chat, Group: r.Group, Owner: r.Owner, Root: r.Root, Dir: r.Dir, Branch: r.Branch, Control: r.Control}
			}
			if err := os.WriteFile(filepath.Join(r.Dir, "file"), []byte("edited"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := s.save(); err != nil {
				t.Fatal(err)
			}
			reopen := func() *store {
				t.Helper()
				next, err := openStore(s.dir, s.cfg)
				if err != nil {
					t.Fatal(err)
				}
				return next
			}
			next := reopen()
			if !next.valid(t.Context(), next.Sessions[r.ID]) {
				t.Fatal("rejected an edited checkout")
			}
			replaceTaskCheckout(t, r)
			if next.valid(t.Context(), next.Sessions[r.ID]) {
				t.Error("accepted a replacement while running")
			}
			recovered := reopen()
			if r.Archived {
				recovered.route(inbound("restore", "feature"))
				if !recovered.Sessions[r.ID].Archived {
					t.Error("restored an archive into a new worktree")
				}
			} else if got := recovered.route(inbound("task", "continue")); got.Task != "" {
				t.Error("admitted work in a replacement after restart")
			}
		})
	}
}

/* TestServiceCheckoutReplacement checks both Git path reuse and migration on a verified recovery. */
func TestServiceCheckoutReplacement(t *testing.T) {
	for _, scenario := range []string{"in-place", "redirected", "legacy"} {
		t.Run(scenario, func(t *testing.T) {
			s := testState(t)
			main := s.cfg.Projects["a"].Root
			src := filepath.Join(t.TempDir(), "source")
			if _, err := git(main, "worktree", "add", "-q", "--detach", src, "HEAD"); err != nil {
				t.Fatal(err)
			}
			s.cfg.Projects["a"] = Project{Root: src}
			r := s.Sessions[s.route(inbound("new", "linked")).Session]
			if r == nil {
				t.Fatal("no session")
			}
			admin := r.ProjectGitDir
			if scenario == "legacy" {
				// Reconstruct only the fields stored before the source checkout was recorded.
				*r = Session{ID: r.ID, Name: r.Name, Project: r.Project, Chat: r.Chat, Group: r.Group, Owner: r.Owner, Root: r.Root, Dir: r.Dir, Branch: r.Branch, Control: r.Control}
			}
			if err := s.save(); err != nil {
				t.Fatal(err)
			}
			next, err := openStore(s.dir, s.cfg)
			if err != nil {
				t.Fatal(err)
			}
			if !next.valid(t.Context(), next.Sessions[r.ID]) {
				t.Fatal("rejected unchanged source")
			}
			if err := next.save(); err != nil {
				t.Fatal(err)
			}
			replacement := src
			if scenario == "legacy" {
				if _, err := git(main, "worktree", "move", src, src+"-moved"); err != nil {
					t.Fatal(err)
				}
			} else if _, err := git(main, "worktree", "remove", src); err != nil {
				t.Fatal(err)
			}
			if scenario != "in-place" {
				replacement = filepath.Join(t.TempDir(), "source")
			}
			if _, err := git(main, "worktree", "add", "-q", "-b", "replacement", replacement, "HEAD"); err != nil {
				t.Fatal(err)
			}
			if scenario != "in-place" {
				if err := os.Symlink(replacement, src); err != nil {
					t.Skip(err)
				}
			}
			if scenario != "legacy" {
				now, err := git(replacement, "rev-parse", "--absolute-git-dir")
				if err != nil || now != admin {
					t.Fatalf("expected Git to reuse %q, got %q, %v", admin, now, err)
				}
			}
			again, err := openStore(s.dir, s.cfg)
			if err != nil {
				t.Fatal(err)
			}
			if again.valid(t.Context(), again.Sessions[r.ID]) || again.route(inbound("task", "continue")).Task != "" {
				t.Fatal("accepted replacement checkout after restart")
			}
		})
	}
}

/* TestServiceProjectRootRedirection checks the source checkout independently of the shared Git directory. */
func TestServiceProjectRootRedirection(t *testing.T) {
	s := testState(t)
	main := s.cfg.Projects["a"].Root
	parent := t.TempDir()
	source, other, moved := filepath.Join(parent, "source"), filepath.Join(parent, "other"), filepath.Join(parent, "moved")
	for _, dir := range []string{source, other} {
		if _, err := git(main, "worktree", "add", "--quiet", "--detach", dir, "HEAD"); err != nil {
			t.Fatal(err)
		}
	}
	s.cfg.Projects["a"] = Project{Root: source}
	out := s.route(inbound("new", "linked"))
	r := s.Sessions[out.Session]
	if r == nil || !s.valid(t.Context(), r) {
		t.Fatal(out)
	}
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	if _, err := git(main, "worktree", "move", source, moved); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, source); err != nil {
		t.Skip(err)
	}
	cfgRoot, err := CanonicalProjectRoot(source)
	if err != nil {
		t.Fatal(err)
	}
	next, err := openStore(s.dir, Config{Projects: map[string]Project{"a": {Root: cfgRoot}}})
	if err != nil {
		t.Fatal(err)
	}
	if next.valid(t.Context(), next.Sessions[r.ID]) {
		t.Error("accepted redirected source in the same Git repository")
	}
	got := next.route(inbound("task", "continue"))
	if got.Task != "" {
		t.Error("admitted work after source replacement")
	}
}

/* TestServiceProjectRootRestart checks both new and previously saved root spellings. */
func TestServiceProjectRootRestart(t *testing.T) {
	s := testState(t)
	root := s.cfg.Projects["a"].Root
	created := s.route(inbound("new", "feature"))
	r := s.Sessions[created.Session]
	if r == nil {
		t.Fatal(created)
	}
	for _, tc := range []struct {
		name, saved, configured string
	}{
		{"unchanged", root, root},
		{"separator", root, root + "/"},
		{"dot", root, root + "/."},
		{"legacy", root + "/.", root},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r.Root = tc.saved
			if tc.name == "legacy" {
				r.ProjectGitDir = ""
				r.ProjectIdentity = ""
				r.TaskIdentity = ""
			}
			if err := s.save(); err != nil {
				t.Fatal(err)
			}
			next, err := openStore(s.dir, Config{Projects: map[string]Project{"a": {Root: tc.configured}}})
			if err != nil {
				t.Fatal(err)
			}
			got := next.route(inbound("task", "continue"))
			if got.Task == "" || got.Session != r.ID || next.Sessions[r.ID].Dir != r.Dir {
				t.Fatalf("could not continue the saved session: %+v", got)
			}
		})
	}
}

/* TestServiceProjectRootIdentity distinguishes worktrees sharing a Git directory. */
func TestServiceProjectRootIdentity(t *testing.T) {
	s := testState(t)
	root := s.cfg.Projects["a"].Root
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	s.cfg.Projects["a"] = Project{Root: root + "/."}
	r, err := s.create(t.Context(), inbound("new", "feature"), "feature")
	if err != nil {
		t.Fatal(err)
	}
	if r.Root != resolved {
		t.Errorf("saved root %q, want %q", r.Root, resolved)
	}
	s.cfg.Projects["a"] = Project{Root: r.Dir}
	if s.valid(t.Context(), r) {
		t.Error("resumed from another checkout of the same repository")
	}
	child := filepath.Join(r.Dir, "child")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(child, link); err != nil {
		t.Skip(err)
	}
	s.cfg.Projects["a"] = Project{Root: link + "/.."}
	if s.valid(t.Context(), r) {
		t.Error("ignored a symlink before .. and resumed from another checkout")
	}
}

/* TestProjectRootAtAdmissionAndReuse prevents Git discovery from crossing a configured root. */
func TestProjectRootAtAdmissionAndReuse(t *testing.T) {
	root := repo(t)
	child := filepath.Join(root, "child")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	s, err := openStore(t.TempDir(), Config{Projects: map[string]Project{"a": {Root: root}}})
	if err != nil {
		t.Fatal(err)
	}
	m := inbound("task", "go")
	r, err := s.create(t.Context(), m, "valid")
	if err != nil || !s.valid(t.Context(), r) {
		t.Fatalf("expected a usable worktree: %v", err)
	}
	s.cfg.Projects["a"] = Project{Root: child}
	r.Root = child
	if s.valid(t.Context(), r) {
		t.Error("reused a worktree for a subdirectory of its project")
	}
	if _, err := s.create(t.Context(), m, "subdirectory"); err == nil {
		t.Error("created a worktree from a subdirectory")
	}
	s.cfg.Projects["a"] = Project{Root: root}
	r.Root = root
	if _, err := git(root, "symbolic-ref", "HEAD", "refs/heads/unborn"); err != nil {
		t.Fatal(err)
	}
	if s.valid(t.Context(), r) {
		t.Error("reused a worktree after the project lost its committed HEAD")
	}
}

/* TestValidateProject requires an absolute worktree root with an existing commit. */
func TestValidateProject(t *testing.T) {
	root := repo(t)
	child := filepath.Join(root, "child")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	unborn := t.TempDir()
	if _, err := git(unborn, "init", "-q"); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	for _, invalid := range []string{"", ".", child, filepath.Join(root, ".git"), unborn, t.TempDir()} {
		if err := ValidateProject(invalid); err == nil {
			t.Errorf("accepted invalid project %q", invalid)
		}
	}
	if err := ValidateProject(root); err != nil {
		t.Fatal(err)
	}
}

/* TestGitCancelsPostCheckoutHook exercises Git's real inherited hook pipes. */
func TestGitCancelsPostCheckoutHook(t *testing.T) {
	root := repo(t)
	hooks := t.TempDir()
	ready := filepath.Join(hooks, "ready")
	t.Setenv("SERVICE_TEST_READY", ready)
	script := `#!/bin/sh
trap '' TERM
: > "$SERVICE_TEST_READY"
i=0
while [ "$i" -lt 80 ]; do
    if [ -f "$SERVICE_TEST_READY.release" ]; then
        : > "$SERVICE_TEST_READY.survived"
        exit 1
    fi
    sleep 0.1
    i=$((i+1))
done
`
	if err := os.WriteFile(filepath.Join(hooks, "post-checkout"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "checkout")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := gitContext(ctx, root, "-c", "core.hooksPath="+hooks, "worktree", "add", "--quiet", "--detach", dir, "HEAD")
		done <- err
	}()
	deadline := time.After(15 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		select {
		case err := <-done:
			t.Fatalf("Git exited before the hook started: %v", err)
		case <-deadline:
			t.Fatal("checkout hook did not start")
		case <-time.After(10 * time.Millisecond):
		}
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancellation lost: %v", err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("post-checkout kept Git pipes open after cancellation")
	}
	if err := os.WriteFile(ready+".release", nil, 0600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	if _, err := os.Stat(ready + ".survived"); !os.IsNotExist(err) {
		t.Errorf("checkout hook survived cancellation: %v", err)
	}
}

/* TestGitRejectsExcessOutput bounds memory retained for metadata commands. */
func TestGitRejectsExcessOutput(t *testing.T) {
	root := repo(t)
	file := filepath.Join(root, "oversized")
	if err := os.WriteFile(file, make([]byte, (1<<20)+1), 0600); err != nil {
		t.Fatal(err)
	}
	hash, err := git(root, "hash-object", "-w", file)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := git(root, "cat-file", "blob", hash); err == nil || out != "" {
		t.Errorf("oversized output returned %d bytes, err = %v", len(out), err)
	}
}
