package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func harness(t *testing.T, run Runner) (*Coordinator, chan Message) {
	t.Helper()
	s := testState(t)
	messages := make(chan Message, 200)
	c := New(s, run, func(m Message) { messages <- m })
	t.Cleanup(func() { c.Stop(); c.Wait() })
	return c, messages
}

func receive(t *testing.T, ch chan Message, kind string) Message {
	t.Helper()
	deadline := time.After(30 * time.Second)
	for {
		select {
		case m := <-ch:
			if m.Kind == kind {
				return m
			}
		case <-deadline:
			t.Fatal("no " + kind)
		}
	}
}

func input(t *testing.T, c *Coordinator, m Message) {
	t.Helper()
	if err := c.Input(m); err != nil {
		t.Fatal(err)
	}
}

func TestDecisions(t *testing.T) {
	c, ch := harness(t, func(ctx context.Context, s Session, prompt string, ask Interact) (string, error) {
		a, err := ask(ctx, Message{Kind: "approval", Text: "test"})
		if err != nil {
			return "", err
		}
		if a.Op != "allow" {
			return "", errors.New("denied")
		}
		a, err = ask(ctx, Message{Kind: "question", Text: "which?"})
		return a.Text, err
	})
	m := inbound("task", "hi")
	input(t, c, m)
	input(t, c, m)
	q := receive(t, ch, "approval")
	ans := inbound("allow", "")
	ans.User = "other"
	ans.Task = q.Task
	ans.Request = q.Request
	input(t, c, ans)
	receive(t, ch, "notice")
	ans.ID = newID()
	ans.User = m.User
	input(t, c, ans)
	q = receive(t, ch, "question")
	ans.ID = newID()
	input(t, c, ans)
	receive(t, ch, "notice")
	ans.Op = "answer"
	ans.Request = q.Request
	ans.ID = newID()
	ans.Text = "yes"
	input(t, c, ans)
	if got := receive(t, ch, "result"); got.Text != "yes" {
		t.Fatal(got)
	}
}

func TestControlAndFIFO(t *testing.T) {
	start := make(chan string, 5)
	release := make(chan struct{}, 3)
	c, ch := harness(t, func(ctx context.Context, s Session, p string, ask Interact) (string, error) {
		if p == "" {
			return "history", nil
		}
		start <- p
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-release:
			return "done", nil
		}
	})
	input(t, c, inbound("task", "first"))
	v := c.List()[0]
	<-start
	input(t, c, inbound("task", "second"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := c.Takeover(ctx, v.ID); e == nil {
		t.Fatal("cancelled acquisition")
	}
	if c.List()[0].State != "remote" {
		t.Fatal(c.List())
	}
	var wg sync.WaitGroup
	wg.Add(1)
	var err error
	go func() { defer wg.Done(); v2, e := c.Takeover(context.Background(), v.ID); v.Token = v2.Token; err = e }()
	receive(t, ch, "notice")
	input(t, c, inbound("task", "ignored"))
	release <- struct{}{}
	if p := <-start; p != "second" {
		t.Fatal(p)
	}
	release <- struct{}{}
	wg.Wait()
	if err != nil || v.Token == "" {
		t.Fatal(v, err)
	}
	if _, e := c.Takeover(context.Background(), v.ID); e == nil {
		t.Fatal("second writer")
	}
	if _, e := c.Local(context.Background(), v.ID, "bad", "hi", nil); e == nil {
		t.Fatal("stale token")
	}
	if s, e := c.Local(context.Background(), v.ID, v.Token, "", nil); e != nil || s != "history" {
		t.Fatal(s, e)
	}
	if e := c.Release(v.ID, v.Token, false); e != nil {
		t.Fatal(e)
	}
	if c.List()[0].State != "local" {
		t.Fatal(c.List())
	}
	v, err = c.Takeover(context.Background(), v.ID)
	if err != nil {
		t.Fatal(err)
	}
	if e := c.Release(v.ID, v.Token, true); e != nil || c.List()[0].State != "remote" {
		t.Fatal(e, c.List())
	}
}

func TestDeadlinesAndCapacity(t *testing.T) {
	synctest.Test(t, testDeadlinesAndCapacity)
}

func testDeadlinesAndCapacity(t *testing.T) {
	c, ch := harness(t, func(ctx context.Context, s Session, p string, ask Interact) (string, error) {
		if p == "question" {
			_, e := ask(ctx, Message{Kind: "question"})
			return "", e
		}
		<-ctx.Done()
		return "", ctx.Err()
	})
	if c.limit != 4 {
		t.Fatal(c.limit)
	}
	c.limit = 1
	c.queueTime = time.Millisecond * 50
	c.runTime = time.Second * 3
	c.waitTime = time.Millisecond * 50
	input(t, c, inbound("task", "first"))
	a := receive(t, ch, "progress")
	input(t, c, inbound("task", "second"))
	if m := receive(t, ch, "result"); m.Task == a.Task || m.State != "timeout" {
		t.Fatal(m)
	}
	cancel := inbound("cancel", "")
	cancel.Task = a.Task
	input(t, c, cancel)
	if got := receive(t, ch, "result"); got.State != "cancelled" {
		t.Fatal(got)
	}
	input(t, c, inbound("task", "question"))
	if got := receive(t, ch, "result"); got.State != "timeout" {
		t.Fatal(got)
	}
	c.runTime = time.Millisecond * 50
	input(t, c, inbound("task", "last"))
	if got := receive(t, ch, "result"); got.State != "timeout" {
		t.Fatal(got)
	}
}
