package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

/*
TestShutdownDuringCheckout ensures that actions persisted while a checkout
is blocked never publish its delivery ID, project selection, or session.
*/
func TestShutdownDuringCheckout(t *testing.T) {
	c, events := harness(t, nil)
	root := c.s.cfg.Projects["a"].Root
	hooks := t.TempDir()
	t.Setenv("SERVICE_TEST_HOOK", hooks)
	if _, err := git(root, "config", "core.hooksPath", hooks); err != nil {
		t.Fatal(err)
	}
	script := `#!/bin/sh
: > "$SERVICE_TEST_HOOK/started"
while ! test -f "$SERVICE_TEST_HOOK/stop"; do sleep 0.05; done
`
	if err := os.WriteFile(filepath.Join(hooks, "post-checkout"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	defer os.WriteFile(filepath.Join(hooks, "stop"), nil, 0600)
	m := inbound("task", "start")
	m.Group = false
	if err := c.Dispatch(m); err != nil {
		t.Fatal(err)
	}
	watchdog := time.After(20 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(hooks, "started")); err == nil {
			break
		}
		select {
		case <-watchdog:
			t.Fatal("checkout not started")
		case <-time.After(10 * time.Millisecond):
		}
	}
	if err := c.Dispatch(m); err != nil {
		t.Fatal(err)
	}
	action := inbound("cancel", "")
	input(t, c, action)
	if ack := receive(t, events, "ack"); ack.ID != action.ID {
		t.Fatal("premature acknowledgement", ack)
	}
	before, e := openStore(c.s.dir, c.s.cfg)
	if e != nil || len(before.Seen) != 1 || len(before.Sessions) != 0 || len(before.Projects) != 0 || len(before.Notices) != 0 {
		t.Fatal("partial admission", e)
	}
	c.Stop()
	done := make(chan struct{})
	go func() { c.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("shutdown left checkout running")
	}
	if len(c.s.Sessions) != 0 || len(c.s.Pending) != 0 || len(c.s.Seen) != 1 || len(c.s.Projects) != 0 {
		t.Fatal("published an admission after shutdown")
	}
}

/*
TestControlsDuringOwnershipChecks blocks local progress reporting or history
validation while a separate session needs a timely answer. Neither wait may
hold the scheduler lock, grant a second lease, or reopen the paused session.
*/
func TestControlsDuringOwnershipChecks(t *testing.T) {
	for _, handoff := range []bool{false, true} {
		name := "takeover"
		if handoff {
			name = "return"
		}
		t.Run(name, func(t *testing.T) {
			c, events := harness(t, func(ctx context.Context, _ Session, prompt string, ask Interact) (string, error) {
				if prompt == "wait" {
					<-ctx.Done()
					return "", ctx.Err()
				}
				reply, e := ask(ctx, Message{Kind: "approval", Text: "approve?"})
				return reply.Op, e
			})
			input(t, c, inbound("task", "approve"))
			request := receive(t, events, "approval")
			other := inbound("new", "other")
			other.Chat = "owner"
			input(t, c, other)
			id := receive(t, events, "notice").Session
			var v View
			if handoff {
				var err error
				v, err = c.Takeover(t.Context(), id)
				if err != nil {
					t.Fatal(err)
				}
			} else {
				other = inbound("task", "wait")
				other.Chat = "owner"
				input(t, c, other)
			}
			entered, release := make(chan struct{}), make(chan struct{})
			check := func() error { close(entered); <-release; return nil }
			done := make(chan error, 1)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if handoff {
				c.check = func(context.Context, Session) error { return check() }
				go func() { done <- c.Release(id, v.Token, true) }()
			} else {
				go func() { _, e := c.TakeoverWithProgress(ctx, id, func(int) error { return check() }); done <- e }()
			}
			select {
			case <-entered:
			case err := <-done:
				t.Fatal("skipped check", err)
			case <-time.After(10 * time.Second):
				t.Fatal("check did not start")
			}
			defer func() {
				cancel()
				close(release)
				err := <-done
				if (err != nil) == handoff {
					t.Error("unexpected ownership result", err)
				}
			}()
			m := inbound("allow", "")
			m.Task, m.Request = request.Task, request.Request
			m.ExpiresAt = time.Now().Add(1600 * time.Millisecond).UnixMilli()
			answered := make(chan error, 1)
			go func() { answered <- c.Input(m) }()
			select {
			case err := <-answered:
				if err != nil {
					t.Fatal(err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("ownership check blocked unrelated approval")
			}
			if got := receive(t, events, "result"); got.Task != request.Task || got.Text != "allow" {
				t.Fatal(got)
			}
			if _, err := c.Takeover(t.Context(), id); err == nil {
				t.Error("granted a second lease")
			}
			if handoff {
				if _, err := c.Local(t.Context(), id, v.Token, "write", nil); err == nil {
					t.Error("local write during handoff")
				}
				if err := c.Release(id, v.Token, false); err == nil {
					t.Error("detached during handoff")
				}
			}
		})
	}
}
