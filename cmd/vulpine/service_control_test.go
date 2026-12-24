package main

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zts0hg/vulpine/internal/service"
)

/* TestControlEndpointAuthenticationAndStop rejects untrusted readers and closes live connections. */
func TestControlEndpointAuthenticationAndStop(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "chat")
	unlock, err := acquireServiceLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	stop, err := startServiceControl(t.Context(), dir, &controlFixture{})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	endpoint, err := readControlEndpoint(dir)
	if err != nil {
		t.Fatal(err)
	}
	wrong := endpoint
	wrong.Key = "wrong"
	if _, err := listControlled(t.Context(), wrong); err == nil {
		t.Fatal("unauthenticated session listing")
	}
	conn, err := net.DialTimeout("tcp", endpoint.address(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	stop()
	if _, err := readControlEndpoint(dir); !os.IsNotExist(err) {
		t.Fatalf("endpoint not removed: %v", err)
	}
	conn.SetDeadline(time.Now().Add(time.Second))
	var data [128]byte
	for {
		if _, err := conn.Read(data[:]); err != nil {
			if errors.Is(err, os.ErrDeadlineExceeded) {
				t.Fatal("connection left open")
			}
			break
		}
	}
}

/* controlFixture requires the granted token, then records the explicit return decision. */
type controlFixture struct {
	view      service.View
	released  chan bool
	withdrawn chan struct{}
}

/* List offers one private service session. */
func (f *controlFixture) List() []service.View { return []service.View{f.view} }

/* TakeoverWithProgress simulates waiting or granting a controller. */
func (f *controlFixture) TakeoverWithProgress(ctx context.Context, id string, waiting func(int) error) (service.View, error) {
	if id != f.view.ID {
		return service.View{}, errors.New("wrong id")
	}
	if f.view.Pending > 0 {
		if err := waiting(f.view.Pending); err != nil {
			return service.View{}, err
		}
		<-ctx.Done()
		close(f.withdrawn)
		return service.View{}, ctx.Err()
	}
	v := f.view
	v.Token = "private-token"
	return v, nil
}

/* Local verifies the request-response path before returning local-only text. */
func (f *controlFixture) Local(ctx context.Context, id, token, text string, ask service.Interact) (string, error) {
	if token != "private-token" || id != f.view.ID {
		return "", errors.New("bad control identity")
	}
	if text == "" {
		return "saved history", nil
	}
	if text != "work" {
		return "", errors.New("unexpected task")
	}
	a, err := ask(ctx, service.Message{Kind: "approval", Text: "operation"})
	if err != nil || a.Op != "allow" {
		return "", errors.New("missing approval")
	}
	a, err = ask(ctx, service.Message{Kind: "question", Text: "pick", Options: []string{"one", "two"}})
	if err != nil || a.Op != "answer" || a.Text != "two" {
		return "", errors.New("missing answer")
	}
	return "local result", nil
}

/* Release records only accepted handoff decisions. */
func (f *controlFixture) Release(id, token string, handoff bool) error {
	if id != f.view.ID || token != "private-token" {
		return errors.New("bad release token")
	}
	f.released <- handoff
	return nil
}

/* setupControl runs authenticated loopback IPC using a temporary home. */
func setupControl(t *testing.T, pending int) (string, *controlFixture) {
	t.Helper()
	home := t.TempDir()
	dir := filepath.Join(home, ".vulpine", "services", "chat")
	unlock, err := acquireServiceLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(unlock)
	f := &controlFixture{service.View{ID: "uid", Name: "login", Project: "app", Chat: "team", Dir: t.TempDir(), State: "remote", Pending: pending}, make(chan bool, 3), make(chan struct{})}
	stop, err := startServiceControl(t.Context(), dir, f)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return home, f
}

/* TestServiceControlClient exercises list, direct takeover, local decisions and release. */
func TestServiceControlClient(t *testing.T) {
	for _, tc := range []struct {
		name    string
		args    []string
		input   string
		handoff bool
	}{
		{"choose", []string{"sessions"}, "1\nwork\nallow\n2\n/handoff\nyes\n", true},
		{"exit", []string{"takeover", "uid"}, "work\nallow\ntwo\n/exit\nyes\n", true},
		{"defer", []string{"takeover", "uid"}, "work\nallow\ntwo\n/exit\nno\n", false},
		{"disconnect", []string{"takeover", "uid"}, "work\nallow\ntwo\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, f := setupControl(t, 0)
			var out bytes.Buffer
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			before, err := os.Getwd()
			if err != nil {
				t.Fatal(err)
			}
			if err := serviceClient(ctx, home, tc.args, strings.NewReader(tc.input), &out); err != nil {
				t.Fatalf("%v: %s", err, out.String())
			}
			after, err := os.Getwd()
			if err != nil || before != after {
				t.Fatal("process directory not restored")
			}
			for _, want := range []string{"app", "team", "login", f.view.Dir, "saved history", "operation", "pick", "local result", "本地"} {
				if !strings.Contains(out.String(), want) {
					t.Errorf("missing %q in %s", want, out.String())
				}
			}
			if strings.Contains(out.String(), "private-token") {
				t.Fatal("leaked controller token")
			}
			select {
			case got := <-f.released:
				if got != tc.handoff {
					t.Fatalf("handoff=%v", got)
				}
			case <-ctx.Done():
				t.Fatal("release not acknowledged")
			}
		})
	}
}

/* TestServiceControlWithdraw cancels the pending request before changing directories. */
func TestServiceControlWithdraw(t *testing.T) {
	home, f := setupControl(t, 2)
	var out bytes.Buffer
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if err := serviceClient(ctx, home, []string{"takeover", "uid"}, strings.NewReader("/withdraw\n"), &out); err != nil {
		t.Fatal(err)
	}
	select {
	case <-f.withdrawn:
	case <-ctx.Done():
		t.Fatal("drain request not cancelled")
	}
	if !strings.Contains(out.String(), "2") || strings.Contains(out.String(), "saved history") {
		t.Fatal(out.String())
	}
}

/* TestControlDisconnectDuringApproval verifies that a disconnect cancels an active question and never authorizes return. */
func TestControlDisconnectDuringApproval(t *testing.T) {
	home, f := setupControl(t, 0)
	e, err := readControlEndpoint(filepath.Join(home, ".vulpine", "services", "chat"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	c, err := openControl(ctx, e)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.send(controlFrame{Kind: "takeover", ID: f.view.ID}); err != nil {
		t.Fatal(err)
	}
	grant, err := c.receive()
	if err != nil || grant.Kind != "attached" || len(grant.Views) != 1 || grant.Views[0].Token != "" {
		t.Fatalf("invalid grant: %v", err)
	}
	if err := c.send(controlFrame{Kind: "prompt", Text: "work"}); err != nil {
		t.Fatal(err)
	}
	question, err := c.receive()
	if err != nil || question.Event.Kind != "approval" {
		t.Fatal("expected approval request")
	}
	c.Close()
	select {
	case handoff := <-f.released:
		if handoff {
			t.Fatal("connection loss returned an active session")
		}
	case <-ctx.Done():
		t.Fatal("disconnect did not release controller")
	}
}

/* TestControlLostReturnReceipt rechecks current ownership over an independent connection. */
func TestControlLostReturnReceipt(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	home, f := setupControl(t, 0)
	endpoint, err := readControlEndpoint(filepath.Join(home, ".vulpine", "services", "chat"))
	if err != nil {
		t.Fatal(err)
	}
	a, b := net.Pipe()
	client, server := newControlConn(ctx, a), newControlConn(ctx, b)
	defer client.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer server.Close()
		if first, err := server.receive(); err != nil || first.Kind != "prompt" {
			t.Error("missing history request", err)
			return
		}
		if err := server.send(controlFrame{Kind: "result"}); err != nil {
			t.Error(err)
			return
		}
		if req, err := server.receive(); err != nil || req.Kind != "handoff" {
			t.Error("missing return request", err)
		}
	}()
	var out bytes.Buffer
	term := controlTerminal{output: &out, lines: make(chan string, 2)}
	term.lines <- "/handoff"
	term.lines <- "yes"
	err = term.run(ctx, client, f.view, endpoint)
	<-done
	if err == nil || !strings.Contains(err.Error(), "当前状态为 remote") || strings.Contains(out.String(), "已交还") {
		t.Fatal(err, out.String())
	}
}

/* TestControlUnavailableSiblingDoesNotBlockSelection keeps another package's broken setup isolated. */
func TestControlUnavailableSiblingDoesNotBlockSelection(t *testing.T) {
	home, _ := setupControl(t, 0)
	sibling := filepath.Join(home, ".vulpine", "services", "broken")
	if err := os.Mkdir(sibling, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sibling, "control.json"), []byte("unreadable"), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := serviceClient(t.Context(), home, []string{"sessions"}, strings.NewReader("\n"), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "broken") || !strings.Contains(out.String(), "uid") {
		t.Fatal(out.String())
	}
}
