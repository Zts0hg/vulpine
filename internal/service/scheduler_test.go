package service

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

/* TestGlobalCapacityAndCancellation holds four independent runs while testing the queue. */
func TestGlobalCapacityAndCancellation(t *testing.T) {
	started := make(chan string, 6)
	release := make(chan struct{}, 6)
	c, ch := harness(t, func(ctx context.Context, s Session, p string, ask Interact) (string, error) {
		started <- p
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-release:
			return p, nil
		}
	})
	for _, p := range []string{"a", "b", "c", "d", "e"} {
		m := inbound("task", p)
		m.Chat = p
		input(t, c, m)
	}
	for range 4 {
		if got := <-started; got == "e" {
			t.Fatal("exceeded parallelism")
		}
	}
	c.mu.Lock()
	if len(c.queue) != 1 || len(c.active) != 4 {
		c.mu.Unlock()
		t.Fatal("expected four running and one queued")
	}
	q := c.queue[0].base
	c.mu.Unlock()
	m := inbound("cancel", "")
	m.Chat, m.Task = q.Chat, q.Task
	input(t, c, m)
	if got := receive(t, ch, "result"); got.State != "cancelled" || got.Task != q.Task {
		t.Fatal(got)
	}
	for range 4 {
		release <- struct{}{}
	}
	for range 4 {
		if got := receive(t, ch, "result"); got.State != "completed" {
			t.Fatal(got)
		}
	}
	if len(started) != 0 {
		t.Fatal("cancelled job ran")
	}
}

/* TestWaitBudgetPausesExecution uses virtual time for separate question deadlines. */
func TestWaitBudgetPausesExecution(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, ch := harness(t, func(ctx context.Context, s Session, p string, ask Interact) (string, error) {
			for range 2 {
				time.Sleep(2 * time.Second)
				if _, e := ask(ctx, Message{Kind: "question", Text: "which?"}); e != nil {
					return "", e
				}
			}
			<-ctx.Done()
			return "", ctx.Err()
		})
		c.waitTime, c.runTime = 10*time.Second, 5*time.Second
		now := time.Now()
		input(t, c, inbound("task", "go"))
		for range 2 {
			q := receive(t, ch, "question")
			time.Sleep(9 * time.Second)
			m := inbound("answer", "yes")
			m.Task, m.Request = q.Task, q.Request
			input(t, c, m)
		}
		if got := receive(t, ch, "result"); got.State != "timeout" || time.Since(now) != 23*time.Second {
			t.Fatal(got, time.Since(now))
		}
	})
}

/* TestFailedApprovalDelivery keeps a failed request from granting permission. */
func TestFailedApprovalDelivery(t *testing.T) {
	c, ch := harness(t, func(ctx context.Context, s Session, p string, ask Interact) (string, error) {
		m, e := ask(ctx, Message{Kind: "approval", Text: "allow?"})
		if m.Op == "allow" || e == nil {
			t.Error("granted after delivery failure")
		}
		return "", e
	})
	input(t, c, inbound("task", "go"))
	q := receive(t, ch, "approval")
	input(t, c, Message{Kind: "receipt", ID: q.ID, Error: "delivery failed"})
	late := inbound("allow", "")
	late.Request, late.Task = q.Request, q.Task
	input(t, c, late)
	if got := receive(t, ch, "result"); got.State != "failed" {
		t.Fatal(got)
	}
}
