package service

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

/* route performs a synchronous admission against a test-owned store. */
func (s *store) route(m Message) Message {
	return (router{s, context.Background(), func(run func()) { run() }}).route(m)
}

/* repo builds a local project with both tracked and uncommitted files. */
func repo(t *testing.T) string {
	t.Helper()
	p := t.TempDir()
	if err := os.WriteFile(filepath.Join(p, "file"), []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	env := append(gitEnv(),
		"HOME="+home,
		"XDG_CONFIG_HOME="+filepath.Join(home, ".config"),
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL="+os.DevNull,
	)
	for _, a := range [][]string{{"init", "-q"}, {"add", "file"}, {"-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-qm", "base"}} {
		c := exec.Command("git", a...)
		c.Dir = p
		c.Env = env
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatal(string(out), err)
		}
	}
	if err := os.WriteFile(filepath.Join(p, "file"), []byte("dirty"), 0600); err != nil {
		t.Fatal(err)
	}
	return p
}

/* inbound makes a shared group request. */
func inbound(op, text string) Message {
	return Message{Kind: "input", ID: newID(), Chat: "g", User: "wang", Group: true, Allowed: []string{"a"}, Project: "a", Op: op, Text: text}
}

/* testState loads a private coordinator store. */
func testState(t *testing.T) *store {
	t.Helper()
	s, e := openStore(t.TempDir(), Config{Projects: map[string]Project{"a": {Root: repo(t)}, "b": {Root: repo(t)}}})
	if e != nil {
		t.Fatal(e)
	}
	return s
}

/* TestProjectAndPersonalSelection covers changes of authorization and project scope. */
func TestProjectAndPersonalSelection(t *testing.T) {
	s := testState(t)
	m := inbound("task", "go")
	m.Group = false
	m.Project = ""
	m.Allowed = []string{"a", "b"}
	if got := s.route(m); got.Kind != "projects" || len(s.Sessions) != 0 {
		t.Fatal(got)
	}
	m.Op = "project"
	m.Text = "b"
	if got := s.route(m); got.Project != "b" {
		t.Fatal(got)
	}
	m.Op = "task"
	m.Text = "go"
	if got := s.route(m); got.Project != "b" || got.Task == "" {
		t.Fatal(got)
	}
	m.Allowed = []string{"a"}
	if got := s.route(m); got.Kind != "projects" || got.Task != "" {
		t.Fatal(got)
	}
	m.Group = true
	m.Project = "a"
	m.Op = "project"
	m.Text = "b"
	if got := s.route(m); got.Kind != "notice" || got.Task != "" {
		t.Fatal(got)
	}
	m.Allowed = nil
	m.Op = "task"
	if got := s.route(m); got.Task != "" || len(s.Sessions) != 1 {
		t.Fatal(got)
	}
}

/* TestRevokedPrivateProjectRequiresReselection keeps a revoked default invalid across restarts. */
func TestRevokedPrivateProjectRequiresReselection(t *testing.T) {
	for _, tc := range []struct {
		name, op, kind string
		allowed        []string
	}{
		{"only another project remains", "task", "projects", []string{"b"}},
		{"no access", "task", "notice", nil},
		{"inspect projects", "projects", "projects", []string{"b"}},
		{"inspect sessions", "sessions", "projects", []string{"b"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := testState(t)
			m := inbound("project", "a")
			m.Group, m.Project, m.Allowed = false, "", []string{"a", "b"}
			if got := s.route(m); got.Project != "a" {
				t.Fatal(got)
			}
			m.Op, m.Text, m.Allowed = tc.op, "run", tc.allowed
			for range 2 {
				got := s.route(m)
				if got.Kind != tc.kind || got.Project != "" || got.Task != "" || !slices.Equal(got.Options, tc.allowed) {
					t.Fatal("revoked project was exposed or replaced", got)
				}
			}
			if err := s.save(); err != nil {
				t.Fatal(err)
			}
			reopened, err := openStore(s.dir, s.cfg)
			if err != nil {
				t.Fatal(err)
			}
			for _, allowed := range [][]string{{"a", "b"}, {"a"}} {
				m.Op, m.Allowed = "task", allowed
				got := reopened.route(m)
				if got.Kind != "projects" || !slices.Equal(got.Options, allowed) || got.Project != "" || got.Task != "" || len(reopened.Sessions) != 0 {
					t.Fatal("access restoration reactivated a revoked selection", got)
				}
			}
			m.Op, m.Text, m.Allowed = "project", "b", []string{"a", "b"}
			if got := reopened.route(m); got.Project != "b" || got.Task != "" {
				t.Fatal(got)
			}
			m.Op, m.Text = "task", "resend"
			if got := reopened.route(m); got.Project != "b" || got.Task == "" {
				t.Fatal(got)
			}
		})
	}
}

/* TestPrivateProjectScope distinguishes first use from an unrelated sender's revocation. */
func TestPrivateProjectScope(t *testing.T) {
	s := testState(t)
	m := inbound("sessions", "")
	m.Group, m.Project, m.Allowed = false, "", nil
	if got := s.route(m); got.Kind != "notice" || got.Project != "" {
		t.Fatal(got)
	}
	m.Allowed = []string{"a"}
	if got := s.route(m); got.Kind != "sessions" || got.Project != "a" {
		t.Fatal("first authorized use requires no selection", got)
	}
	other := m
	other.Allowed = []string{"b"}
	other.Group, other.Project = true, "b"
	if got := s.route(other); got.Project != "b" {
		t.Fatal(got)
	}
	other.Group, other.Project, other.User = false, "", "li"
	if got := s.route(other); got.Project != "b" {
		t.Fatal(got)
	}
	other.Allowed = []string{"a"}
	if got := s.route(other); got.Kind != "projects" {
		t.Fatal(got)
	}
	m.Allowed = []string{"a", "b"}
	if got := s.route(m); got.Project != "a" {
		t.Fatal("unrelated authorization changed the private default", got)
	}
}

/* TestPrivateRevocationDuringReply permits the linked turn while requiring a fresh default. */
func TestPrivateRevocationDuringReply(t *testing.T) {
	s := testState(t)
	m := inbound("new", "linked")
	m.Group, m.Project, m.Allowed = false, "", []string{"b"}
	b := s.route(m)
	if b.Session == "" || b.Project != "b" {
		t.Fatal(b)
	}
	m.Op, m.Text, m.Allowed = "project", "a", []string{"a", "b"}
	if got := s.route(m); got.Project != "a" {
		t.Fatal(got)
	}
	m.Op, m.Text, m.Session, m.Allowed = "task", "once", b.Session, []string{"b"}
	if got := s.route(m); got.Session != b.Session || got.Project != "b" || got.Task == "" {
		t.Fatal(got)
	}
	m.Session, m.Allowed = "", []string{"a", "b"}
	if got := s.route(m); got.Kind != "projects" || got.Task != "" {
		t.Fatal("reply preserved or replaced a revoked default", got)
	}
}

/* TestLinkedAndSharedSessions covers implicit use, per-user selection and reply isolation. */
func TestLinkedAndSharedSessions(t *testing.T) {
	s := testState(t)
	a := s.route(inbound("task", "one"))
	if a.Task == "" {
		t.Fatal(a)
	}
	m := inbound("new", "pay")
	m.User = "li"
	b := s.route(m)
	if b.Session == "" || b.Session == a.Session {
		t.Fatal(b)
	}
	if got := s.route(inbound("task", "ambiguous")); got.Kind != "sessions" {
		t.Fatal(got)
	}
	m.Op = "task"
	m.Session = a.Session
	if got := s.route(m); got.Session != a.Session || got.Task == "" {
		t.Fatal(got)
	}
	m.Session = ""
	if got := s.route(m); got.Session != b.Session {
		t.Fatal(got)
	}
	m.Session = a.Session
	m.Chat = "else"
	if got := s.route(m); got.Task != "" {
		t.Fatal(got)
	}
}

// TestPrivateSelectorAfterSwitch verifies both project-switch commands and picker callbacks.
func TestPrivateSelectorAfterSwitch(t *testing.T) {
	s := testState(t)
	m := inbound("new", "one")
	m.Group, m.Project = false, ""
	a := s.route(m)
	m.Op, m.Text, m.Allowed = "project", "b", []string{"a", "b"}
	if a.Session == "" || s.route(m).Project != "b" {
		t.Fatal("could not switch away from A")
	}
	for _, op := range []string{"sessions", "select", "archive", "restore"} {
		m.Op, m.Project, m.Session, m.Text = op, "a", a.Session, ""
		if op == "sessions" {
			m.Session, m.Text = "", "archived"
		}
		got := s.route(m)
		if got.Kind != "notice" || !strings.Contains(got.Text, "失效") || len(got.Items) != 0 || got.Task != "" || s.Sessions[a.Session].Archived {
			t.Errorf("stale %s produced %+v", op, got)
		}
	}
	m.Op, m.Project, m.Session, m.Text = "sessions", "", "", ""
	if got := s.route(m); got.Kind != "sessions" || got.Project != "b" {
		t.Fatal("lost current choice", got)
	}
	m.Project, m.Text = "b", "archived"
	if got := s.route(m); got.Kind != "sessions" || got.State != "archived" || got.Project != "b" {
		t.Fatal("valid card expired", got)
	}
}

/* TestSessionPickerArchiveView distinguishes a view request from task text and session names. */
func TestSessionPickerArchiveView(t *testing.T) {
	s := testState(t)
	a := s.route(inbound("new", "archived"))
	b := s.route(inbound("new", "pay"))
	if a.Session == "" || b.Session == "" {
		t.Fatal(a, b)
	}
	want := []Item{{a.Session, "archived", "remote"}, {b.Session, "pay", "remote"}}
	for _, tc := range []struct{ name, op, text, state string }{
		{"ordinary task", "task", "archived", ""},
		{"duplicate name", "new", "archived", ""},
		{"ordinary picker", "sessions", "", ""},
		{"archive picker", "sessions", "archived", "archived"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := inbound(tc.op, tc.text)
			m.User = "li"
			got := s.route(m)
			if got.Kind != "sessions" || got.State != tc.state || !slices.Equal(got.Items, want) || got.Task != "" {
				t.Fatalf("want picker state %q and items %v, got %+v", tc.state, want, got)
			}
		})
	}
}

/* TestAmbiguousNameAndID requires explicit selection rather than arbitrary sort order. */
func TestAmbiguousNameAndID(t *testing.T) {
	s := testState(t)
	a := s.route(inbound("new", "000"))
	b := s.route(inbound("new", a.Session))
	if b.Session == "" {
		t.Fatal(b)
	}
	if got := s.route(inbound("select", a.Session)); got.Kind != "sessions" {
		t.Fatal("ambiguous selection", got)
	}
}

/* TestWorktreeRetention verifies separate commits, archive and missing-directory recovery. */
func TestWorktreeRetention(t *testing.T) {
	s := testState(t)
	a := s.route(inbound("new", "alpha"))
	b := s.route(inbound("new", "beta"))
	x, y := s.Sessions[a.Session], s.Sessions[b.Session]
	if x.Dir == y.Dir || x.Branch == y.Branch {
		t.Fatal(x, y)
	}
	if data, e := os.ReadFile(filepath.Join(x.Dir, "file")); e != nil || string(data) != "original" {
		t.Fatal(string(data), e)
	}
	m := inbound("archive", "")
	m.Session = x.ID
	s.route(m)
	if !x.Archived {
		t.Fatal(x)
	}
	m.Op = "restore"
	s.route(m)
	if x.Archived {
		t.Fatal(x)
	}
	m.Op = "archive"
	s.route(m)
	if err := os.Rename(x.Dir, x.Dir+"-moved"); err != nil {
		t.Fatal(err)
	}
	m.Op = "restore"
	s.route(m)
	if !x.Archived {
		t.Fatal("missing workspace recovered")
	}
	m.Op = "task"
	m.Session = y.ID
	m.Text = "work"
	s.route(m)
	m.Op = "archive"
	s.route(m)
	if y.Archived {
		t.Fatal("busy session archived")
	}
}

/* TestRestartDoesNotReplay verifies recoverable state and atomic rejection. */
func TestRestartDoesNotReplay(t *testing.T) {
	c, _ := harness(t, func(ctx context.Context, _ Session, _ string, _ Interact) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	})
	s := c.s
	m := inbound("task", "request")
	input(t, c, m)
	state := filepath.Join(s.dir, "state.json")
	snapshot, err := os.ReadFile(state)
	if err != nil {
		t.Fatal(err)
	}
	c.Stop()
	c.Wait()
	if err := os.WriteFile(state, snapshot, 0600); err != nil {
		t.Fatal(err)
	}
	r, e := openStore(s.dir, s.cfg)
	if e != nil {
		t.Fatal(e)
	}
	if len(r.Pending) != 0 || len(r.Notices) != 1 {
		t.Fatal(r.Pending, r.Notices)
	}
	var reply []Message
	next := New(r, func(context.Context, Session, string, Interact) (string, error) {
		t.Error("replayed interrupted task")
		return "", nil
	}, func(result Message) { reply = append(reply, result) })
	input(t, next, m)
	next.Stop()
	next.Wait()
	if len(reply) != 1 || reply[0].Kind != "ack" || reply[0].ID != m.ID || len(r.Pending) != 0 {
		t.Fatal(reply)
	}
	if err := os.WriteFile(filepath.Join(s.dir, "state.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, e := openStore(s.dir, s.cfg); e == nil {
		t.Fatal("accepted corrupt metadata")
	}

}
