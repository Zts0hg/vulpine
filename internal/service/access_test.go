package service

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

// TestServiceRouteRecovery checks deduplicated outcomes and interrupted selection notices.
func TestServiceRouteRecovery(t *testing.T) {
	c, events := harness(t, nil)
	for _, command := range []struct{ op, text, kind string }{
		{"sessions", "", "sessions"},
		{"new", "login", "notice"},
		{"select", "login", "notice"},
		{"new", "login", "sessions"},
	} {
		m := inbound(command.op, command.text)
		m.State = "track"
		input(t, c, m)
		out := receive(t, events, command.kind)
		check := func(ack Message) {
			t.Helper()
			if ack.Kind != "ack" || ack.State != "resolved" || ack.ID != m.ID || ack.Chat != m.Chat ||
				ack.Session != out.Session || ack.Session != "" && ack.Project != out.Project || ack.Text != "" || ack.Task != "" {
				t.Errorf("route for %s: expected %q, got %+v", m.Op, out.Session, ack)
			}
		}
		input(t, c, m)
		check(receive(t, events, "ack"))
		recovered, err := Open(c.s.dir, c.s.cfg, nil, func(v Message) { events <- v }, nil)
		if err != nil {
			t.Fatal(err)
		}
		query := Message{Kind: "resolve", ID: m.ID, Chat: m.Chat}
		if err := recovered.Input(query); err != nil {
			t.Error(err)
		} else {
			check(receive(t, events, "ack"))
			query.Chat = "different"
			input(t, recovered, query)
			if got := receive(t, events, "ack"); got.Session != "" || got.Project != "" {
				t.Error("cross-chat lookup", got)
			}
		}
		recovered.Stop()
		recovered.Wait()
		if len(events) != 0 || len(c.s.Pending) != 0 {
			t.Fatal("reconciliation replayed output or work")
		}
	}
}

/* TestAccessUpdate checks that an adapter refusal can only invalidate a saved preference. */
func TestAccessUpdate(t *testing.T) {
	c, events := harness(t, nil)
	m := Message{Kind: "access", ID: "refused", Chat: "dm", User: "wang", Allowed: []string{"b"}}
	k := key(m.Chat, m.User)
	others := map[string]string{key("dm", "li"): "a", key("other", "wang"): "a"}
	maps.Copy(c.s.Projects, others)
	check := func() {
		t.Helper()
		input(t, c, m)
		if len(events) != 1 || !reflect.DeepEqual(<-events, Message{Kind: "ack", ID: m.ID}) {
			t.Fatal("expected only the access acknowledgement")
		}
		if len(c.s.Seen)+len(c.s.Sessions)+len(c.s.Pending)+len(c.s.Notices) != 0 {
			t.Fatal("access update published an admission")
		}
	}
	check()
	if !maps.Equal(others, c.s.Projects) {
		t.Fatal("access changed first use or another private chat", c.s.Projects)
	}
	c.s.Projects[k] = "b"
	check()
	if c.s.Projects[k] != "b" {
		t.Fatal("cleared an authorized project")
	}
	for _, allowed := range [][]string{nil, {}, {"b"}} {
		c.s.Projects[k] = "a"
		if err := c.s.save(); err != nil {
			t.Fatal(err)
		}
		m.Allowed = allowed
		check()
		reopened, err := openStore(c.s.dir, c.s.cfg)
		if err != nil {
			t.Fatal(err)
		}
		expected := maps.Clone(others)
		expected[k] = ""
		if !maps.Equal(expected, reopened.Projects) || len(reopened.Seen) != 0 {
			t.Fatal("revocation lost across restart", reopened.metadata)
		}
		got := reopened.route(Message{Kind: "input", Chat: m.Chat, User: m.User, Op: "sessions", Allowed: []string{"a"}})
		if got.Kind != "projects" {
			t.Fatal("restoration skipped reselection", got)
		}
	}
}

/* TestAccessUpdateOrder keeps a refusal behind the selection that preceded it. */
func TestAccessUpdateOrder(t *testing.T) {
	c, events := harness(t, nil)
	release := holdOtherCheckout(t, c)
	m := Message{Kind: "input", ID: "select", Chat: "dm", User: "wang", Op: "project", Text: "a", Allowed: []string{"a"}}
	if err := c.Dispatch(m); err != nil {
		t.Fatal(err)
	}
	if err := c.Dispatch(Message{Kind: "access", ID: "deny", Chat: m.Chat, User: m.User}); err != nil {
		t.Fatal(err)
	}
	release()
	m.ID, m.Op, m.Text = "inspect", "sessions", ""
	input(t, c, m)
	var acks []string
	var last Message
	for len(events) != 0 {
		last = <-events
		if last.Kind == "ack" {
			acks = append(acks, last.ID)
		}
	}
	if len(acks) != 4 || !slices.Equal(acks[1:], []string{"select", "deny", "inspect"}) || last.Kind != "projects" {
		t.Fatal("refusal overtook selection", acks, last)
	}
}

/* TestPrivateActionAccess applies current grants even when a delivery was already handled. */
func TestPrivateActionAccess(t *testing.T) {
	c, events := harness(t, nil)
	m := Message{Kind: "input", ID: "action", Chat: "dm", User: "wang", Op: "cancel", Task: "expired", Allowed: []string{"b"}}
	k := key(m.Chat, m.User)
	for attempt := range 2 {
		c.s.Projects[k] = "a"
		if err := c.s.save(); err != nil {
			t.Fatal(err)
		}
		input(t, c, m)
		receive(t, events, "ack")
		if attempt == 0 {
			receive(t, events, "notice")
		} else if len(events) != 0 {
			t.Fatal("duplicate action issued a second notice")
		}
		reopened, err := openStore(c.s.dir, c.s.cfg)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := reopened.Projects[k]; !ok || got != "" {
			t.Errorf("action kept revoked preference %q", got)
		}
	}
	c.s.Projects[k] = "b"
	m.Allowed = []string{"a", "b"}
	input(t, c, m)
	if c.s.Projects[k] != "b" || len(events) != 1 {
		t.Fatal("replay changed a valid preference or repeated the operation")
	}
}

/* TestAccessSaveFailure stops intake without acknowledging an uncommitted revocation. */
func TestAccessSaveFailure(t *testing.T) {
	c, events := harness(t, nil)
	m := Message{Kind: "access", ID: "denied", Chat: "dm", User: "wang"}
	c.s.Projects[key(m.Chat, m.User)] = "a"
	path := filepath.Join(c.s.dir, "state.json")
	if err := os.Rename(path, path+".bak"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := c.Input(m); err == nil || !c.stopped || len(events) != 0 {
		t.Fatal("expected a fatal write error without acknowledgement", err)
	}
}
