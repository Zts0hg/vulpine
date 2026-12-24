package service

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

/*
TestServiceMCPWarningAfterRestart snapshots an unfinished remote task
after an external call has returned but before a human decision.
*/
func TestServiceMCPWarningAfterRestart(t *testing.T) {
	c, events := harness(t, func(ctx context.Context, _ Session, _ string, interact Interact) (string, error) {
		for range 2 {
			if _, err := interact(ctx, Message{Kind: "mcp_uncertain"}); err != nil {
				return "", err
			}
		}
		_, err := interact(ctx, Message{Kind: "approval", Text: "confirm"})
		return "", err
	})
	first, second := inbound("task", "one"), inbound("task", "two")
	input(t, c, first)
	decision := receive(t, events, "approval")
	input(t, c, second)
	state := filepath.Join(c.s.dir, "state.json")
	snapshot, err := os.ReadFile(state)
	if err != nil {
		t.Fatal(err)
	}
	c.Stop()
	c.Wait()
	if err := os.WriteFile(state, snapshot, 0600); err != nil {
		t.Fatal(err)
	}
	reopened, err := openStore(c.s.dir, c.s.cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(reopened.Pending) != 0 || len(reopened.Notices) != 2 {
		t.Fatal("lost interrupted tasks", reopened.Notices)
	}
	seen := map[string]bool{}
	for _, m := range reopened.Notices {
		seen[m.Reply] = true
		if m.State != "interrupted" || m.Kind != "result" || m.Chat != first.Chat || m.Session != decision.Session || !strings.Contains(m.Text, "上次任务中断") {
			t.Fatal("lost interrupted task attribution", m)
		}
		count := 0
		if m.Task == decision.Task {
			count = 1
		}
		if strings.Count(m.Text, mcpWarning) != count {
			t.Errorf("warning count should be %d for %q, got %q", count, m.Reply, m.Text)
		}
	}
	if !seen[first.ID] || !seen[second.ID] || reopened.reserve(first, time.Now()) || reopened.reserve(second, time.Now()) {
		t.Fatal("lost interrupted task or permitted redelivery")
	}
}

/* TestMissingApplicationDirectory keeps an omitted application separate from an unused one. */
func TestMissingApplicationDirectory(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "app-one")
	s, err := openStore(dir, Config{})
	if err != nil {
		t.Fatal(err)
	}
	m := inbound("task", "once")
	s.reserve(m, time.Now())
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	backup := dir + ".bak"
	if err := os.Rename(dir, backup); err != nil {
		t.Fatal(err)
	}
	if reset, err := openStore(dir, Config{}); err == nil {
		t.Fatalf("omitted application admitted duplicate=%v", reset.reserve(m, time.Now()))
	}
	if _, err := os.Lstat(dir); !os.IsNotExist(err) {
		t.Fatalf("missing app was recreated: %v", err)
	}
	if _, err := openStore(filepath.Join(root, "app-two"), Config{}); err != nil {
		t.Fatal("new application", err)
	}
	if err := os.Rename(backup, dir); err != nil {
		t.Fatal(err)
	}
	restored, err := openStore(dir, Config{})
	if err != nil || restored.reserve(m, time.Now()) {
		t.Fatal("restored state lost deduplication", err)
	}
}

/* TestMissingPublishedState keeps a lost delivery ledger from admitting a duplicate after restart. */
func TestMissingPublishedState(t *testing.T) {
	for _, op := range []string{"task", "sessions"} {
		t.Run(op, func(t *testing.T) {
			c, events := harness(t, func(context.Context, Session, string, Interact) (string, error) {
				return "complete", nil
			})
			m := inbound(op, "once")
			input(t, c, m)
			if op == "task" {
				result := receive(t, events, "result")
				if result.State != "completed" {
					t.Fatal(result)
				}
				input(t, c, Message{Kind: "receipt", ID: result.ID})
			} else if got := receive(t, events, "sessions"); len(got.Items) != 0 {
				t.Fatal("expected no checkouts", got)
			}
			c.Stop()
			c.Wait()
			path := filepath.Join(c.s.dir, "state.json")
			saved, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			reopened, err := openStore(c.s.dir, c.s.cfg)
			if err == nil {
				t.Fatalf("lost state accepted as first use, duplicate admitted=%v", reopened.reserve(m, time.Now()))
			}
			if !strings.Contains(err.Error(), "state.json") {
				t.Errorf("missing recovery instructions: %v", err)
			}
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Fatalf("unexpected replacement state: %v", err)
			}
			if err := os.WriteFile(path, saved, 0600); err != nil {
				t.Fatal(err)
			}
			restored, err := openStore(c.s.dir, c.s.cfg)
			if err != nil || restored.reserve(m, time.Now()) || len(restored.Sessions) != len(c.s.Sessions) {
				t.Fatal("restored state did not retain the original admission", err)
			}
		})
	}
}

/* TestMissingStateWithSurvivingData covers partial restores without a publication marker. */
func TestMissingStateWithSurvivingData(t *testing.T) {
	for _, name := range []string{"runtime", "worktrees"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.MkdirAll(filepath.Join(dir, name, "session12345"), 0700); err != nil {
				t.Fatal(err)
			}
			if _, err := openStore(dir, Config{}); err == nil {
				t.Fatal("discarded evidence of a previous admission")
			}
		})
	}
}

/* TestAdmissionPublication disallows a saved delivery without the pending task. */
func TestAdmissionPublication(t *testing.T) {
	s := testState(t)
	s.cfg.InitializeSession = func(_ string, storage string) (string, error) {
		return "empty", os.MkdirAll(filepath.Join(storage, "sessions", "empty"), 0700)
	}
	m := inbound("task", "first")
	s.reserve(m, time.Now())
	out := s.route(m)
	if out.Task == "" {
		t.Fatal(out)
	}
	before, e := openStore(s.dir, s.cfg)
	if e != nil || len(before.Seen) != 0 || len(before.Sessions) != 0 {
		t.Fatal("partial acceptance", e)
	}
	if e := s.save(); e != nil {
		t.Fatal(e)
	}
	after, e := openStore(s.dir, s.cfg)
	if e != nil || len(after.Notices) != 1 || len(after.Seen) != 1 {
		t.Fatal("incomplete recovery", e)
	}
	files, e := filepath.Glob(filepath.Join(s.dir, "creating-*"))
	if e != nil || len(files) > 0 {
		t.Fatal(files, e)
	}
}

/* TestConcurrentAcceptanceAndLocalRecovery checks one writer across restart. */
func TestConcurrentAcceptanceAndLocalRecovery(t *testing.T) {
	c, ch := harness(t, func(ctx context.Context, s Session, p string, ask Interact) (string, error) { return "complete", nil })
	m := inbound("task", "once")
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if e := c.Input(m); e != nil {
				t.Error(e)
			}
		})
	}
	wg.Wait()
	result := receive(t, ch, "result")
	v, e := c.Takeover(t.Context(), result.Session)
	if e != nil {
		t.Fatal(e)
	}
	if e := c.Release(v.ID, v.Token, false); e != nil {
		t.Fatal(e)
	}
	c.Stop()
	c.Wait()
	s, e := openStore(c.s.dir, c.s.cfg)
	if e != nil || len(s.Notices) != 2 || s.Notices[result.ID].Kind != "result" || s.Sessions[v.ID].Control != "local" || s.reserve(m, s.Seen[m.ID].Add(24*time.Hour)) {
		t.Fatal(e, "lost durable state")
	}
	for id, n := range s.Notices {
		if id != result.ID && (n.Kind != "notice" || n.Session != v.ID || n.Chat != v.Chat) {
			t.Fatal("lost control transition", n)
		}
	}
	if !s.reserve(m, time.Now().Add(25*time.Hour)) {
		t.Fatal("deduplication did not expire")
	}
}

/* TestOccupiedAndInvalidWorkspace refuses incompatible projects without publishing a session. */
func TestOccupiedAndInvalidWorkspace(t *testing.T) {
	s := testState(t)
	s.cfg.Projects["b"] = Project{Root: t.TempDir()}
	m := inbound("task", "x")
	m.Project = "b"
	m.Allowed = []string{"b"}
	if got := s.route(m); got.Task != "" || len(s.Sessions) != 0 {
		t.Fatal(got)
	}
	path := filepath.Join(s.dir, "worktrees")
	if e := os.WriteFile(path, []byte("occupied"), 0600); e != nil {
		t.Fatal(e)
	}
	if got := s.route(inbound("task", "x")); got.Task != "" || len(s.Sessions) != 0 {
		t.Fatal(got)
	}
	if data, e := os.ReadFile(path); e != nil || string(data) != "occupied" {
		t.Fatal("damaged occupied path", e)
	}
}

/* TestBackgroundSaveFailure reaches the foreground even without another message. */
func TestBackgroundSaveFailure(t *testing.T) {
	finish := make(chan struct{})
	c, _ := harness(t, func(ctx context.Context, s Session, p string, ask Interact) (string, error) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-finish:
			return "done", nil
		}
	})
	input(t, c, inbound("task", "test"))
	path := filepath.Join(c.s.dir, "state.json")
	if e := os.Rename(path, path+".bak"); e != nil {
		t.Fatal(e)
	}
	if e := os.Mkdir(path, 0700); e != nil {
		t.Fatal(e)
	}
	close(finish)
	select {
	case err := <-c.Failed():
		if err == nil {
			t.Fatal("expected storage error")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("service did not notice storage failure")
	}
}
