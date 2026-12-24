package service

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

/* TestActionConfirmation checks a successful response is distinct from transport acknowledgement. */
func TestActionConfirmation(t *testing.T) {
	c, ch := harness(t, func(ctx context.Context, s Session, p string, ask Interact) (string, error) {
		m, err := ask(ctx, Message{Kind: "approval", Text: "file"})
		return m.Op, err
	})
	input(t, c, inbound("task", "hi"))
	request := receive(t, ch, "approval")
	answer := inbound("allow", "")
	answer.Task = request.Task
	answer.Request = request.Request
	input(t, c, answer)
	select {
	case m := <-ch:
		if m.Kind != "ack" {
			t.Fatal(m)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no receipt")
	}
	m := <-ch
	if m.Kind != "notice" || !strings.Contains(m.Text, "批准") || m.User != "wang" {
		t.Fatal(m)
	}
}

/* TestNoAdmissionOnSaveFailure prevents execution after a state write fails. */
func TestNoAdmissionOnSaveFailure(t *testing.T) {
	c, ch := harness(t, func(ctx context.Context, s Session, p string, ask Interact) (string, error) {
		t.Error("unexpected execution")
		return "", nil
	})
	input(t, c, inbound("new", "login"))
	receive(t, ch, "notice")
	f := filepath.Join(c.s.dir, "state.json")
	if err := os.Rename(f, f+".bak"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(f, 0700); err != nil {
		t.Fatal(err)
	}
	if err := c.Input(inbound("task", "x")); err == nil {
		t.Fatal("accepted after failure")
	}
}

/* TestLinkedPrivateTaskRetainsOriginalProject rejects unauthorized stale card selections. */
func TestLinkedPrivateTaskRetainsOriginalProject(t *testing.T) {
	s := testState(t)
	m := inbound("new", "client")
	m.Group = false
	a := s.route(m)
	m.Allowed = []string{"a", "b"}
	m.Op = "project"
	m.Text = "b"
	s.route(m)
	m.Op = "task"
	m.Session = a.Session
	m.Text = "test"
	if got := s.route(m); got.Project != "a" || got.Task == "" {
		t.Fatal(got)
	}
	m.Session = ""
	if got := s.route(m); got.Project != "b" || got.Task == "" {
		t.Fatal(got)
	}
	m.Allowed = []string{"b"}
	m.Session = a.Session
	if got := s.route(m); got.Task != "" || got.Project == "a" {
		t.Fatal(got)
	}
}
