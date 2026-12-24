package service

import (
	"context"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

/* TestExpiredApprovalCannotWinLock emulates a deadline callback delayed by another admission. */
func TestExpiredApprovalCannotWinLock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, ch := harness(t, func(ctx context.Context, s Session, p string, ask Interact) (string, error) {
			m, e := ask(ctx, Message{Kind: "approval", Text: "allow?"})
			return m.Op, e
		})
		c.waitTime = time.Second
		input(t, c, inbound("task", "work"))
		request := receive(t, ch, "approval")
		c.mu.Lock()
		c.active[request.Session].clock.Stop()
		c.mu.Unlock()
		time.Sleep(2 * time.Second)
		answer := inbound("allow", "")
		answer.Request, answer.Task = request.Request, request.Task
		input(t, c, answer)
		if got := receive(t, ch, "result"); got.State != "timeout" {
			t.Fatal("late approval", got)
		}
	})
}

/* TestExpiredCallbackCannotApprove models a delayed adapter submission. */
func TestExpiredCallbackCannotApprove(t *testing.T) {
	c, ch := harness(t, func(ctx context.Context, s Session, p string, ask Interact) (string, error) {
		m, e := ask(ctx, Message{Kind: "approval", Text: "allow?"})
		return m.Op, e
	})
	input(t, c, inbound("task", "work"))
	request := receive(t, ch, "approval")
	answer := inbound("allow", "")
	answer.Request, answer.Task = request.Request, request.Task
	answer.ExpiresAt = time.Now().Add(-time.Second).UnixMilli()
	input(t, c, answer)
	if got := receive(t, ch, "result"); got.State != "failed" {
		t.Fatal("expired grant", got)
	}
}

/*
	TestServiceMCPCompletionBoundary keeps dispatch paused through local

cleanup, reports an uncertain remote result, then allows takeover and work.
*/
func TestServiceMCPCompletionBoundary(t *testing.T) {
	for _, mode := range []string{"cancel", "timeout", "server-timeout", "completed"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start, proceed := make(chan struct{}), make(chan struct{})
				order := make(chan string, 3)
				c, ch := harness(t, func(ctx context.Context, s Session, p string, ask Interact) (string, error) {
					order <- p
					if p != "one" {
						return p, nil
					}
					close(start)
					if mode == "cancel" || mode == "timeout" {
						<-ctx.Done()
					}
					<-proceed
					if mode != "completed" {
						_, _ = ask(ctx, Message{Kind: "mcp_uncertain"})
					}
					return "reported", ctx.Err()
				})
				c.runTime = time.Second
				input(t, c, inbound("task", "one"))
				<-start
				first := receive(t, ch, "progress")
				<-order
				input(t, c, inbound("task", "two"))
				if mode == "cancel" {
					m := inbound("cancel", "")
					m.Task = first.Task
					input(t, c, m)
				} else if mode == "timeout" {
					time.Sleep(2 * time.Second)
				}
				synctest.Wait()
				if len(order) != 0 {
					t.Fatal("a second task started before the local call returned")
				}
				close(proceed)
				res := receive(t, ch, "result")
				if strings.Contains(res.Text, "外部 MCP 操作效果未确认") != (mode != "completed") {
					t.Errorf("terminal disclosure: %q", res.Text)
				}
				if <-order != "two" || receive(t, ch, "result").Text != "two" {
					t.Fatal("next task blocked or inherited the warning")
				}
				if _, err := c.Takeover(t.Context(), first.Session); err != nil {
					t.Fatal(err)
				}
			})
		})
	}
}

/* TestUncertainTermination holds a cancelled runner until it confirms its last operation. */
func TestUncertainTermination(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		started := make(chan string, 3)
		c, ch := harness(t, func(ctx context.Context, s Session, p string, ask Interact) (string, error) {
			started <- p
			if p == "first" {
				_, _ = ask(ctx, Message{Kind: "progress", Text: "write_file"})
				<-ctx.Done()
				select {
				case <-done:
				case <-time.After(2 * time.Minute):
				}
				return "", ctx.Err()
			}
			return p, nil
		})
		c.runTime = time.Second
		input(t, c, inbound("task", "first"))
		if <-started != "first" {
			t.Fatal("wrong order")
		}
		input(t, c, inbound("task", "next"))
		time.Sleep(2 * time.Second)
		other := inbound("task", "unrelated")
		other.Chat = "else"
		input(t, c, other)
		if got := <-started; got != "unrelated" {
			t.Fatal("ran before confirmed stop", got)
		}
		if got := receive(t, ch, "result"); got.Text != "unrelated" {
			t.Fatal(got)
		}
		close(done)
		if got := receive(t, ch, "result"); got.State != "timeout" || !strings.Contains(got.Text, "write_file") || !strings.Contains(got.Text, "未确认") {
			t.Fatal(got)
		}
		if got := <-started; got != "next" {
			t.Fatal(got)
		}
	})
}
