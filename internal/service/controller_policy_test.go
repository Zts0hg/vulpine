package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

/* TestLocalAdmissionAndClocks applies the common scheduler while keeping the conversation private. */
func TestLocalAdmissionAndClocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := make(chan string, 5)
		c, ch := harness(t, func(ctx context.Context, s Session, p string, ask Interact) (string, error) {
			started <- p
			if p == "question" {
				_, e := ask(ctx, Message{Kind: "question"})
				return "", e
			}
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(time.Minute):
				return "unbounded", nil
			}
		})
		c.limit = 1
		c.queueTime, c.runTime, c.waitTime = time.Second, 5*time.Second, 2*time.Second
		input(t, c, inbound("new", "local"))
		v, e := c.Takeover(t.Context(), c.List()[0].ID)
		if e != nil {
			t.Fatal(e)
		}
		m := inbound("task", "remote")
		m.Chat = "other"
		input(t, c, m)
		<-started
		if _, e = c.Local(t.Context(), v.ID, v.Token, "queued", nil); e == nil || len(started) != 0 {
			t.Fatal("local task bypassed capacity", e, len(started))
		}
		if r := receive(t, ch, "result"); r.State != "timeout" {
			t.Fatal(r)
		}
		for prompt, d := range map[string]time.Duration{"question": 2 * time.Second, "work": 5 * time.Second} {
			begin := time.Now()
			_, e = c.Local(t.Context(), v.ID, v.Token, prompt, func(ctx context.Context, m Message) (Message, error) { <-ctx.Done(); return Message{}, ctx.Err() })
			if e == nil || time.Since(begin) != d || len(ch) != 0 {
				t.Fatal(prompt, e, time.Since(begin), len(ch))
			}
		}
	})
}

/* TestTimerDoesNotWaitForAdmission holds the lock while the runner's deadline passes. */
func TestTimerDoesNotWaitForAdmission(t *testing.T) {
	started := make(chan context.Context, 1)
	c, _ := harness(t, func(ctx context.Context, s Session, p string, ask Interact) (string, error) {
		started <- ctx
		<-ctx.Done()
		return "", ctx.Err()
	})
	c.runTime = time.Minute
	input(t, c, inbound("task", "go"))
	running := <-started
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, j := range c.active {
		c.arm(j, time.Millisecond, "timeout")
	}
	select {
	case <-running.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("still running after deadline")
	}
}

/* TestControllerNoticesAndArchive checks durable, superseding visibility of control changes. */
func TestControllerNoticesAndArchive(t *testing.T) {
	c, _ := harness(t, nil)
	input(t, c, inbound("new", "private"))
	v, err := c.Takeover(t.Context(), c.List()[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = c.Release(v.ID, v.Token, true); err != nil {
		t.Fatal(err)
	}
	if len(c.s.Notices) != 1 {
		t.Error("missing current status", c.s.Notices)
	}
	for _, n := range c.s.Notices {
		if !strings.Contains(n.Text, "已恢复") {
			t.Fatal(n)
		}
	}
	m := inbound("archive", "")
	m.Session = v.ID
	input(t, c, m)
	if len(c.List()) != 0 {
		t.Error("offered archived session")
	}
	if len(c.s.Notices) != 0 {
		t.Error("archived session retained control notice", c.s.Notices)
	}
}

/* TestInterruptedDrainReportsCurrentOwner avoids sending a stale pause after recovery. */
func TestInterruptedDrainReportsCurrentOwner(t *testing.T) {
	s := testState(t)
	out := s.route(inbound("new", "paused"))
	r := s.Sessions[out.Session]
	r.Control = "draining"
	s.Notices["pause"] = r.reply(inbound("task", ""), "暂停接收")
	if e := s.save(); e != nil {
		t.Fatal(e)
	}
	next, e := openStore(s.dir, s.cfg)
	if e != nil {
		t.Fatal(e)
	}
	if len(next.Notices) != 1 || next.Sessions[r.ID].Control != "remote" {
		t.Fatal("not resumed")
	}
	for _, m := range next.Notices {
		if !strings.Contains(m.Text, "恢复") {
			t.Fatal("stale status", m)
		}
	}
}

/* TestRecheckWorkspaceAtReturn keeps invalid local worktrees paused. */
func TestRecheckWorkspaceAtReturn(t *testing.T) {
	c, _ := harness(t, nil)
	input(t, c, inbound("new", "mine"))
	v, err := c.Takeover(t.Context(), c.List()[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = git(v.Dir, "switch", "--detach"); err != nil {
		t.Fatal(err)
	}
	if err = c.Release(v.ID, v.Token, true); err == nil || c.List()[0].State != "local" {
		t.Fatal("returned invalid worktree")
	}
}

/* TestBacklogRecovery streams more results than a single transport buffer can hold. */
func TestBacklogRecovery(t *testing.T) {
	s := testState(t)
	for i := range 300 {
		id := fmt.Sprint(i)
		s.Notices[id] = Message{ID: id, Chat: "a", Kind: "result", Task: id}
	}
	if e := s.save(); e != nil {
		t.Fatal(e)
	}
	ch := make(chan Message, 300)
	c, e := Open(s.dir, s.cfg, nil, func(m Message) { ch <- m }, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Stop()
	if len(ch) > 128 {
		t.Fatal("overran transport", len(ch))
	}
	for range 300 {
		select {
		case m := <-ch:
			input(t, c, Message{Kind: "receipt", ID: m.ID})
		default:
			t.Fatal("blocked recovery")
		}
	}
	if len(c.s.Notices) > 0 {
		t.Fatal("undelivered backlog")
	}
}

/* TestExplicitVersion verifies the negotiated version for non-handshake messages. */
func TestExplicitVersion(t *testing.T) {
	for _, m := range []Message{inbound("task", "run"), {Kind: "receipt", ID: "a"}} {
		m.Version = 2
		if m.Validate() == nil {
			t.Error("accepted unsupported version", m.Kind)
		}
	}
}

/* TestTakeoverRevalidatesAfterDraining changes the branch while a grant waits. */
func TestTakeoverRevalidatesAfterDraining(t *testing.T) {
	finish := make(chan struct{})
	started := make(chan struct{})
	c, ch := harness(t, func(ctx context.Context, s Session, p string, ask Interact) (string, error) {
		close(started)
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-finish:
			return "finished", nil
		}
	})
	input(t, c, inbound("task", "test"))
	<-started
	v := c.List()[0]
	done := make(chan error, 1)
	progress := make(chan int, 1)
	go func() {
		_, e := c.TakeoverWithProgress(t.Context(), v.ID, func(n int) error { progress <- n; return nil })
		done <- e
	}()
	receive(t, ch, "notice")
	if _, e := git(v.Dir, "switch", "--detach"); e != nil {
		t.Fatal(e)
	}
	close(finish)
	if err := <-done; err == nil || len(progress) != 1 || <-progress != 1 || c.List()[0].State != "remote" {
		t.Fatal("invalid transfer", err)
	}
}

/* TestReturnRequiresSavedRuntime blocks return without a persisted transcript. */
func TestReturnRequiresSavedRuntime(t *testing.T) {
	c, _ := harness(t, nil)
	input(t, c, inbound("new", "mine"))
	v, e := c.Takeover(t.Context(), c.List()[0].ID)
	if e != nil {
		t.Fatal(e)
	}
	c.check = func(context.Context, Session) error { return errors.New("history fault") }
	if err := c.Release(v.ID, v.Token, true); err == nil || c.List()[0].State != "local" {
		t.Fatal("resumed an unsaved session")
	}
	c.check = func(context.Context, Session) error { return nil }
	if err := c.Release(v.ID, v.Token, true); err != nil {
		t.Fatal(err)
	}
}
