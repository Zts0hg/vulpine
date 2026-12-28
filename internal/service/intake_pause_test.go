package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

/* holdOtherCheckout blocks a different project's Git hook until the caller releases it. */
func holdOtherCheckout(t *testing.T, c *Coordinator) func() {
	t.Helper()
	hooks := t.TempDir()
	t.Setenv("SERVICE_TEST_HOOK", hooks)
	if _, err := git(c.s.cfg.Projects["b"].Root, "config", "core.hooksPath", hooks); err != nil {
		t.Fatal(err)
	}
	script := `#!/bin/sh
: > "$SERVICE_TEST_HOOK/started"
while ! test -f "$SERVICE_TEST_HOOK/stop"; do sleep 0.02; done
`
	if err := os.WriteFile(filepath.Join(hooks, "post-checkout"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	release := func() {
		if err := os.WriteFile(filepath.Join(hooks, "stop"), nil, 0600); err != nil {
			t.Error(err)
		}
	}
	t.Cleanup(release)
	slow := inbound("new", "slow")
	slow.Project, slow.Allowed, slow.Chat = "b", []string{"b"}, "elsewhere"
	if err := c.Dispatch(slow); err != nil {
		t.Fatal(err)
	}
	deadline := time.After(20 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(hooks, "started")); err == nil {
			return release
		}
		select {
		case <-deadline:
			t.Fatal("checkout did not start")
		case <-time.After(10 * time.Millisecond):
		}
	}
}

/*
TestPauseAtDispatch keeps the admission worker busy across a handoff and a
withdrawal. Routing still has to honor the selection preceding each submission.
*/
func TestPauseAtDispatch(t *testing.T) {
	c, events := harness(t, func(ctx context.Context, _ Session, prompt string, _ Interact) (string, error) {
		if prompt == "drain" {
			<-ctx.Done()
			return "", ctx.Err()
		}
		if prompt != "other session" && prompt != "resent" {
			t.Errorf("executed without resubmission: %s", prompt)
		}
		return prompt, nil
	})
	input(t, c, inbound("new", "other"))
	other := receive(t, events, "notice").Session
	input(t, c, inbound("new", "default"))
	selected := receive(t, events, "notice").Session
	v, err := c.Takeover(t.Context(), selected)
	if err != nil {
		t.Fatal(err)
	}

	dm := inbound("task", "drain")
	dm.Chat, dm.Group, dm.Project = "private", false, ""
	input(t, c, dm)
	running := receive(t, events, "progress")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	withdrawn := make(chan error, 1)
	go func() { _, err := c.Takeover(ctx, running.Session); withdrawn <- err }()
	if got := receive(t, events, "notice"); got.Session != running.Session || !strings.Contains(got.Text, "暂停") {
		t.Fatal(got)
	}

	release := holdOtherCheckout(t, c)
	dispatch := func(m Message) {
		t.Helper()
		if err := c.Dispatch(m); err != nil {
			t.Fatal(err)
		}
	}
	implicit := inbound("task", "personal default")
	sole := inbound("task", "only private session")
	sole.Chat, sole.Group, sole.Project = dm.Chat, false, ""
	linked := inbound("task", "reply")
	linked.Session = selected
	dispatch(implicit)
	dispatch(sole)
	dispatch(inbound("select", "other"))
	dispatch(linked)
	available := inbound("task", "other session")
	dispatch(available)
	cancel()
	if err := <-withdrawn; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := c.Release(selected, v.Token, true); err != nil {
		t.Fatal(err)
	}
	release()
	input(t, c, inbound("sessions", ""))

	rejected := map[string]string{implicit.ID: selected, sole.ID: running.Session, linked.ID: selected}
	accepted := false
	for len(events) > 0 {
		m := <-events
		if id, ok := rejected[m.Reply]; ok {
			if m.Kind != "notice" || m.Session != id || m.Task != "" || !strings.Contains(m.Text, "重新发送") {
				t.Errorf("input during takeover was not rejected: %+v", m)
			}
			delete(rejected, m.Reply)
		}
		if m.Kind == "progress" && m.State == "queued" && m.Reply == available.ID && m.Session == other {
			accepted = true
		}
	}
	if len(rejected) > 0 || !accepted {
		t.Fatal("missing pause notices or lost selection", rejected, accepted)
	}
	for _, m := range []Message{implicit, sole, linked} {
		input(t, c, m)
		if ack := receive(t, events, "ack"); ack.ID != m.ID {
			t.Fatal(ack)
		}
	}
	linked.ID, linked.Text = newID(), "resent"
	input(t, c, linked)
	for {
		got := receive(t, events, "progress")
		if got.State == "queued" {
			if got.Session != selected || got.Reply != linked.ID {
				t.Fatal(got)
			}
			break
		}
	}
}
