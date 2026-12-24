package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Zts0hg/vulpine/internal/extensionproc"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/packageloader"
	"github.com/Zts0hg/vulpine/internal/service"
)

/*
TestServiceActionsDuringCheckout gates Git after an approval is pending and
a second task is queued. Both card actions must reach the host before Git
is released, while ordinary inputs retain their wire order.
*/
func TestServiceActionsDuringCheckout(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX checkout hook")
	}
	home, dir, root, hooks := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	packageDeliveryGit(t, root, "init", "-q")
	packageDeliveryGit(t, root, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-q", "--allow-empty", "-m", "fixture")
	packageDeliveryGit(t, root, "config", "core.hooksPath", hooks)
	t.Setenv("SERVICE_GATE", hooks)
	hook := `#!/bin/sh
if [ -f "$SERVICE_GATE/block" ]; then
    : > "$SERVICE_GATE/started"
    while [ -f "$SERVICE_GATE/block" ]; do sleep 0.05; done
fi
`
	if err := os.WriteFile(filepath.Join(hooks, "post-checkout"), []byte(hook), 0700); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		if calls.Add(1) == 1 {
			fmt.Fprint(w, `data: {"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"ask","type":"function","function":{"name":"bash","arguments":"{\"command\":\"echo approved > result.txt\"}"}}]},"finish_reason":"tool_calls"}]}`)
		} else {
			fmt.Fprint(w, `data: {"choices":[{"index":0,"delta":{"role":"assistant","content":"done"},"finish_reason":"stop"}]}`)
		}
		fmt.Fprint(w, "\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	cfg := service.Config{Projects: map[string]service.Project{"p": {Root: root}}}
	model := llmconfig.ResolvedConfig{Model: "test", Protocol: "openai", Auth: "none", BaseURL: server.URL}
	ctx, cancel := context.WithCancel(t.Context())
	in, client, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	output, out := io.Pipe()
	child := &packageloader.Service{Service: &extensionproc.Service{Stdout: in, Stdin: out}}
	done := make(chan error, 1)
	go func() {
		defer close(done)
		done <- serveChannel(ctx, home, "channel", dir, child, cfg, serviceModel{resolved: model})
	}()
	block := filepath.Join(hooks, "block")
	defer func() {
		cancel()
		os.Remove(block)
		client.Close()
		output.Close()
		<-done
	}()
	events := make(chan service.Message, 64)
	go func() {
		decoder := json.NewDecoder(output)
		for {
			var event service.Message
			if decoder.Decode(&event) != nil {
				return
			}
			events <- event
		}
	}()
	send := func(m service.Message) {
		t.Helper()
		if err := json.NewEncoder(client).Encode(m); err != nil {
			t.Fatal(err)
		}
	}
	next := func(kind string) service.Message {
		t.Helper()
		deadline := time.After(10 * time.Second)
		for {
			select {
			case err := <-done:
				t.Fatalf("early exit: %v", err)
			case <-deadline:
				t.Fatalf("missing %s", kind)
			case m := <-events:
				if m.Kind == kind {
					return m
				}
			}
		}
	}
	next("init")
	send(service.Message{Kind: "ready", Version: 1, App: "app"})
	input := func(id, op string) service.Message {
		return service.Message{Kind: "input", ID: id, Chat: "chat", User: "user", Allowed: []string{"p"}, Op: op, Text: id}
	}
	send(input("first", "task"))
	approval := next("approval")
	send(input("second", "task"))
	queued := next("progress")
	if queued.State != "queued" || queued.Task == approval.Task {
		t.Fatal(queued)
	}
	if err := os.WriteFile(block, nil, 0600); err != nil {
		t.Fatal(err)
	}
	send(input("slow", "new"))
	timeout := time.After(10 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(hooks, "started")); err == nil {
			break
		}
		select {
		case <-timeout:
			t.Fatal("checkout did not reach hook")
		case <-time.After(10 * time.Millisecond):
		}
	}
	send(input("list", "sessions"))
	stop := input("stop", "cancel")
	stop.Task = queued.Task
	send(stop)
	grant := input("approve", "allow")
	grant.Task, grant.Request = approval.Task, approval.Request
	grant.ExpiresAt = time.Now().Add(1600 * time.Millisecond).UnixMilli()
	send(grant)
	for _, want := range []string{"stop", "approve"} {
		select {
		case <-time.After(2 * time.Second):
			t.Fatalf("no %s acknowledgement during checkout", want)
		case m := <-events:
			if m.Kind == "ack" && m.ID != want {
				t.Fatalf("got %s ahead of %s", m.ID, want)
			} else if m.Kind != "ack" {
				t.Fatal("unexpected event", m)
			}
		}
		if want == "stop" {
			if m := next("result"); m.Task != queued.Task || m.State != "cancelled" {
				t.Fatal(m)
			}
		}
	}
	if m := next("result"); m.Task != approval.Task || m.State != "completed" {
		t.Fatal(m)
	}
	if err := os.Remove(block); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"slow", "list"} {
		if m := next("ack"); m.ID != want {
			t.Fatalf("got %s, expected %s", m.ID, want)
		}
	}
	if m := next("sessions"); len(m.Items) != 2 {
		t.Fatal("out-of-order session selection", m)
	}
}
