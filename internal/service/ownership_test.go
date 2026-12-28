package service

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/*
TestServiceOwnershipPublicationFailure keeps the previously published controller
and notices if a marker check fails after a successful earlier transition.
*/
func TestServiceOwnershipPublicationFailure(t *testing.T) {
	for _, action := range []string{"takeover", "handoff", "first admission"} {
		t.Run(action, func(t *testing.T) {
			c, _ := harness(t, nil)
			state := filepath.Join(c.s.dir, "state.json")
			marker := publicationMarker(c.s.dir)
			var before []byte
			inject := func() {
				t.Helper()
				var err error
				before, err = os.ReadFile(state)
				if err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
				if err := os.Remove(marker); err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
				if err := os.Mkdir(marker, 0700); err != nil {
					t.Fatal(err)
				}
			}
			m := inbound("new", "login")
			want := "remote"
			var id string
			var failure error
			if action == "first admission" {
				inject()
				failure = c.Input(m)
			} else {
				input(t, c, m)
				id = c.List()[0].ID
				if action == "takeover" {
					send := c.send
					c.send = func(v Message) {
						if v.Kind == "notice" && strings.Contains(v.Text, "等待现有任务") {
							inject()
						}
						send(v)
					}
					_, failure = c.Takeover(t.Context(), id)
				} else {
					want = "local"
					v, err := c.Takeover(t.Context(), id)
					if err != nil {
						t.Fatal(err)
					}
					inject()
					failure = c.Release(id, v.Token, true)
				}
			}
			if failure == nil {
				t.Fatal("marker fault did not reach the caller")
			}
			c.Stop()
			c.Wait()
			after, err := os.ReadFile(state)
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if string(before) != string(after) {
				t.Error("failed operation published state or notifications")
			}
			if err := os.Remove(marker); err != nil {
				t.Fatal(err)
			}
			next, err := openStore(c.s.dir, c.s.cfg)
			if err != nil {
				t.Fatal(err)
			}
			if id == "" {
				if len(next.Sessions) != 0 || len(next.Seen) != 0 {
					t.Fatal("failed admission persisted")
				}
			} else if got := next.Sessions[id].Control; got != want {
				t.Fatalf("restored control %q, want %q", got, want)
			}
		})
	}
}

/* TestLocalMCPWarningRecovery covers a lost result, a second disconnect during history delivery and a service restart. */
func TestLocalMCPWarningRecovery(t *testing.T) {
	const warning = "外部 MCP 操作效果未确认"
	for _, mode := range []string{"disconnect", "restart", "connected", "undispatched", "completed"} {
		t.Run(mode, func(t *testing.T) {
			ctx, disconnect := context.WithCancel(t.Context())
			defer disconnect()
			run := func(ctx context.Context, s Session, prompt string, ask Interact) (string, error) {
				switch prompt {
				case "":
					return "history", nil
				case "next":
					return "continued", nil
				}
				if mode != "connected" && mode != "completed" {
					disconnect()
					<-ctx.Done()
				}
				if mode != "undispatched" && mode != "completed" {
					_, _ = ask(ctx, Message{Kind: "mcp_uncertain"})
				}
				return "private local result", ctx.Err()
			}
			c, ch := harness(t, run)
			input(t, c, inbound("new", "checkout"))
			id := c.List()[0].ID
			attach := func() View {
				t.Helper()
				v, err := c.Takeover(t.Context(), id)
				if err != nil {
					t.Fatal(err)
				}
				return v
			}
			v := attach()
			got, err := c.Local(ctx, id, v.Token, "private local task", nil)
			if ctx.Err() != nil {
				if err == nil {
					t.Fatal("disconnected task completed")
				}
			} else if err != nil || strings.Contains(got, warning) != (mode == "connected") {
				t.Fatalf("connected result %q: %v", got, err)
			}
			if err := c.Release(id, v.Token, false); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(c.s.dir, "state.json"))
			if err != nil || strings.Contains(string(data), "private local") {
				t.Fatalf("local task content in metadata: %v", err)
			}
			if mode == "restart" {
				c.Stop()
				c.Wait()
				c, err = Open(c.s.dir, c.s.cfg, run, func(m Message) { ch <- m }, nil)
				if err != nil {
					t.Fatal(err)
				}
				defer func() { c.Stop(); c.Wait() }()
			}
			checkHistory := func(v View, want bool) {
				t.Helper()
				got, err := c.Local(t.Context(), id, v.Token, "", nil)
				if err != nil || !strings.HasPrefix(got, "history") || strings.Contains(got, warning) != want {
					t.Fatalf("recovered history %q, want warning=%v: %v", got, want, err)
				}
			}
			v = attach()
			checkHistory(v, mode != "undispatched" && mode != "completed")
			switch mode {
			case "restart":
				if err := c.Release(id, v.Token, false); err != nil {
					t.Fatal(err)
				}
				v = attach()
				checkHistory(v, true)
				if err := c.Release(id, v.Token, true); err != nil {
					t.Fatal(err)
				}
				checkHistory(attach(), false)
			case "disconnect":
				if got, err := c.Local(t.Context(), id, v.Token, "next", nil); err != nil || got != "continued" {
					t.Fatalf("continuation %q: %v", got, err)
				}
				if err := c.Release(id, v.Token, false); err != nil {
					t.Fatal(err)
				}
				checkHistory(attach(), false)
			}
			for len(ch) > 0 {
				if m := <-ch; m.Kind == "result" || strings.Contains(m.Text, warning) || strings.Contains(m.Text, "private local") {
					t.Fatalf("sent local result to channel: %+v", m)
				}
			}
		})
	}
}

/* TestServiceControlRejectsReplacedTaskCheckout keeps control with the current owner after worktree replacement. */
func TestServiceControlRejectsReplacedTaskCheckout(t *testing.T) {
	for _, owner := range []string{"remote", "local"} {
		t.Run(owner, func(t *testing.T) {
			c, _ := harness(t, func(context.Context, Session, string, Interact) (string, error) {
				return "ok", nil
			})
			input(t, c, inbound("new", "feature"))
			id := c.List()[0].ID
			v, err := c.Takeover(t.Context(), id)
			if err != nil {
				t.Fatal(err)
			}
			prompts := []string{"", "continue"}
			for _, prompt := range prompts {
				if got, err := c.Local(t.Context(), id, v.Token, prompt, nil); err != nil || got != "ok" {
					t.Fatalf("original checkout, prompt %q: %q, %v", prompt, got, err)
				}
			}
			if owner == "remote" {
				if err := c.Release(id, v.Token, true); err != nil {
					t.Fatal(err)
				}
			}
			replaceTaskCheckout(t, c.s.Sessions[id])
			if owner == "remote" {
				if next, err := c.Takeover(t.Context(), id); err == nil || next.Token != "" {
					t.Error("granted takeover of a replacement checkout")
				}
			} else {
				for _, prompt := range prompts {
					if got, err := c.Local(t.Context(), id, v.Token, prompt, nil); err == nil || got != "" {
						t.Errorf("replacement checkout, prompt %q: %q, %v", prompt, got, err)
					}
				}
				if err := c.Release(id, v.Token, true); err == nil {
					t.Error("handed off a replacement checkout")
				}
			}
			if state := c.List()[0].State; state != owner {
				t.Fatalf("control changed from %q to %q", owner, state)
			}
		})
	}
}
