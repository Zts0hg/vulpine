package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zts0hg/vulpine/internal/service"
)

/* controlRace simulates work admitted after listing or an unusually long session. */
type controlRace struct {
	*controlFixture
	history, result string
}

/* List deliberately races ahead of the real admission decision. */
func (h *controlRace) List() []service.View {
	v := h.view
	v.Pending = 0
	return []service.View{v}
}

/* Local returns the exact transcript or an independent terminal result. */
func (h *controlRace) Local(ctx context.Context, id, token, text string, ask service.Interact) (string, error) {
	if text == "" {
		return h.history, nil
	}
	if text != "work" {
		return "", errors.New("unexpected task")
	}
	return h.result, nil
}

/* startControlFixture isolates the local endpoint from other session tests. */
func startControlFixture(t *testing.T, h controlHost) string {
	t.Helper()
	home := t.TempDir()
	dir := filepath.Join(home, ".vulpine", "services", "demo")
	unlock, err := acquireServiceLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(unlock)
	stop, err := startServiceControl(t.Context(), dir, h)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return home
}

/* controlDisplay supplies untrusted text while checking the actual answer on the wire. */
type controlDisplay struct{ *controlFixture }

/* Local sends a transcript, tool events and a result to the terminal in order. */
func (f *controlDisplay) Local(ctx context.Context, id, token, text string, ask service.Interact) (string, error) {
	if text == "" {
		return "历史\n第二行\x1b[2J", nil
	}
	if _, err := ask(ctx, service.Message{Kind: "progress", Text: "进展\r"}); err != nil {
		return "", err
	}
	a, err := ask(ctx, service.Message{Kind: "approval", Text: "审批\b"})
	if err != nil || a.Op != "allow" {
		return "", errors.New("missing approval")
	}
	const raw = "选择\n内容\u009b"
	a, err = ask(ctx, service.Message{Kind: "question", Text: "提问\u2028", Options: []string{"one", raw}})
	if err != nil || a.Text != raw {
		return "", errors.New("changed answer")
	}
	return "结果\a", nil
}

/* TestControlTerminalInvalidPath keeps non-UTF-8 bytes from local filenames out of terminal output. */
func TestControlTerminalInvalidPath(t *testing.T) {
	got := terminalField("local\x9b2K\x1b[2K")
	if strings.ContainsAny(got, "\x1b") || strings.Contains(got, "\x9b") || !strings.Contains(got, "\\x9b") {
		t.Fatalf("unsafe path %q", got)
	}
}

/* TestControlTerminalEscapesDisplay covers both ways to release after a local task. */
func TestControlTerminalEscapesDisplay(t *testing.T) {
	for _, command := range []string{"/handoff", "/exit"} {
		t.Run(command[1:], func(t *testing.T) {
			f := &controlFixture{
				view:     service.View{ID: "uid", Project: "项目", Chat: "群聊\nA", Name: "开发🧑‍💻\x1b[2K\u202e", Dir: t.TempDir()},
				released: make(chan bool, 2),
			}
			home := startControlFixture(t, &controlDisplay{f})
			var out bytes.Buffer
			input := strings.NewReader("1\nwork\nallow\n2\n" + command + "\nyes\n")
			if err := serviceClient(t.Context(), home, []string{"sessions"}, input, &out); err != nil {
				t.Fatal(err)
			}
			got := out.String()
			const dest = "项目 · 群聊\\nA · 开发🧑‍💻\\x1b[2K\\u202e"
			if strings.ContainsAny(got, "\x1b\b\r\a\u009b\u2028\u202e") || strings.Count(got, dest) != 3 {
				t.Fatalf("unsafe list, header or consent: %q", got)
			}
			for _, want := range []string{"历史\n第二行\\x1b[2J", "进展\\r", "审批\\b", "提问\\u2028", "2. 选择\\n内容\\u009b", "结果\\a", "交还到 " + dest + "？后续回答可能引用本地讨论。"} {
				if !strings.Contains(got, want) {
					t.Errorf("missing %q in %q", want, got)
				}
			}
			select {
			case handoff := <-f.released:
				if !handoff {
					t.Fatal("release declined")
				}
			default:
				t.Fatal("no release")
			}
		})
	}
}

/* TestControlWithdrawAfterInput covers repeated attempts and a newly occupied session. */
func TestControlWithdrawAfterInput(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		late        bool
	}{
		{"empty", "\n/withdraw\n", false},
		{"other", "not a task\n/withdraw\n", false},
		{"late", "/withdraw\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &controlFixture{view: service.View{ID: "uid", Pending: 2}, withdrawn: make(chan struct{})}
			var h controlHost = f
			if tc.late {
				h = &controlRace{controlFixture: f}
			}
			home := startControlFixture(t, h)
			var out bytes.Buffer
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			if err := serviceClient(ctx, home, []string{"takeover", "uid"}, strings.NewReader(tc.input), &out); err != nil {
				t.Fatalf("withdraw missed: %v, output %s", err, out.String())
			}
			if !strings.Contains(out.String(), "已撤回接管") || !strings.Contains(out.String(), "2") {
				t.Fatal(out.String())
			}
		})
	}
}

/* TestControlDoesNotReplayDrainInput ensures a line read before the grant cannot become a model prompt. */
func TestControlDoesNotReplayDrainInput(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	a, b := net.Pipe()
	client, server := newControlConn(ctx, a), newControlConn(ctx, b)
	defer client.Close()
	defer server.Close()
	term := controlTerminal{output: io.Discard, lines: make(chan string)}
	go func() {
		select {
		case term.lines <- "ignore while waiting":
		case <-ctx.Done():
			return
		}
		server.send(controlFrame{Kind: "attached"})
	}()
	grant, err := term.waitForControl(ctx, client)
	if err != nil || grant.Kind != "attached" {
		t.Fatal(grant.Kind, err)
	}
	close(term.lines)
	if text, ok := term.next(ctx); ok {
		t.Fatalf("replayed input %q", text)
	}
}

/* TestControlLargeHistoryAndResult crosses the frame ceiling both before and after JSON escaping. */
func TestControlLargeHistoryAndResult(t *testing.T) {
	f := &controlFixture{view: service.View{ID: "uid", Dir: t.TempDir()}, released: make(chan bool, 1)}
	h := &controlRace{controlFixture: f, history: strings.Repeat("界", (16<<20)/3+1), result: strings.Repeat("&", (3 << 20))}
	home := startControlFixture(t, h)
	var out bytes.Buffer
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	if err := serviceClient(ctx, home, []string{"takeover", "uid"}, strings.NewReader("work\n/handoff\nyes\n"), &out); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{h.history, h.result} {
		if !bytes.Contains(out.Bytes(), []byte(s+"\n")) {
			t.Fatalf("lost or corrupted %d-byte result", len(s))
		}
	}
	if !<-f.released {
		t.Fatal("did not return control")
	}
}

/* partialControlConn interrupts a single frame. The underlying pipe remains writable. */
type partialControlConn struct {
	net.Conn
	kind string
	err  error
}

/* Write leaves an incomplete JSON object on the wire, like a timed-out socket. */
func (c *partialControlConn) Write(p []byte) (int, error) {
	if c.kind != "" && bytes.Contains(p, []byte(`"Kind":"`+c.kind+`"`)) {
		c.kind = ""
		n, err := c.Conn.Write(p[:1])
		if err != nil {
			return n, err
		}
		return n, c.err
	}
	return c.Conn.Write(p)
}

/* TestControlInterruptedWrite checks that an incomplete frame ends the stream and leaves control paused. */
func TestControlInterruptedWrite(t *testing.T) {
	for _, tc := range []struct {
		kind, prompt string
		err          error
	}{
		{"result", "", os.ErrDeadlineExceeded},
		{"event", "work", os.ErrDeadlineExceeded},
		{"result", "", nil},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			a, b := net.Pipe()
			client := newControlConn(ctx, a)
			defer client.Close()
			server := newControlConn(ctx, &partialControlConn{b, tc.kind, tc.err})
			h := &controlFixture{view: service.View{ID: "uid"}, released: make(chan bool, 1)}
			done := make(chan error, 1)
			go func() {
				defer server.Close()
				err := serveControl(ctx, server, h)
				if err != nil {
					server.send(controlFrame{Error: err.Error()})
				}
				done <- err
			}()
			if err := client.send(controlFrame{Kind: "takeover", ID: "uid"}); err != nil {
				t.Fatal(err)
			}
			if grant, err := client.receive(); err != nil || grant.Kind != "attached" {
				t.Fatalf("missing grant: %v", err)
			}
			if err := client.send(controlFrame{Kind: "prompt", Text: tc.prompt}); err != nil {
				t.Fatal(err)
			}
			if _, err := client.receive(); !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Errorf("truncated %s read as a complete line: %v", tc.kind, err)
			}
			client.Close()
			want := tc.err
			if want == nil {
				want = io.ErrShortWrite
			}
			if err := <-done; !errors.Is(err, want) {
				t.Errorf("server returned %v, want %v", err, want)
			}
			if <-h.released {
				t.Fatal("interrupted write returned control to the channel")
			}
		})
	}
}

/* TestControlFailedWarningDisplay prevents the next prompt or handoff if terminal output is lost. */
func TestControlFailedWarningDisplay(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	a, b := net.Pipe()
	client, server := newControlConn(ctx, a), newControlConn(ctx, b)
	defer client.Close()
	defer server.Close()
	output, writer := io.Pipe()
	output.Close()
	defer writer.Close()
	term := controlTerminal{output: writer}
	go server.sendResult("history\n外部 MCP 操作效果未确认，请检查后再继续。")
	if err := term.readResult(ctx, client); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("continued past an undelivered warning: %v", err)
	}
}

/* failedControlOutput loses only the selected write, even when subsequent output would work. */
type failedControlOutput struct {
	marker string
	shown  bytes.Buffer
	short  bool
}

/* Write fails at the requested prompt while preserving previously displayed text. */
func (w *failedControlOutput) Write(p []byte) (int, error) {
	if bytes.HasPrefix(p, []byte(w.marker)) {
		if w.short {
			return w.shown.Write(p[:len(p)-1])
		}
		return 0, io.ErrClosedPipe
	}
	return w.shown.Write(p)
}

/* TestControlShortProgressDisplay stops before later input after a truncated notification. */
func TestControlShortProgressDisplay(t *testing.T) {
	term := controlTerminal{output: &failedControlOutput{marker: "busy", short: true}}
	err := term.showEvent(controlFrame{Event: service.Message{Kind: "progress", Text: "busy"}})
	if !errors.Is(err, io.ErrShortWrite) {
		t.Fatal(err)
	}
}

/* observedControl records the tasks and decisions the host actually receives. */
type observedControl struct {
	*controlFixture
	received []string
}

/* Local records each submitted task and successful reply in order. */
func (h *observedControl) Local(ctx context.Context, id, token, text string, ask service.Interact) (string, error) {
	if text != "" {
		h.received = append(h.received, text)
	}
	return h.controlFixture.Local(ctx, id, token, text, func(ctx context.Context, event service.Message) (service.Message, error) {
		reply, err := ask(ctx, event)
		if err == nil {
			h.received = append(h.received, reply.Op)
		}
		return reply, err
	})
}

/* TestControlFailedPromptDisplay rejects buffered input when a choice is not fully visible. */
func TestControlFailedPromptDisplay(t *testing.T) {
	const work = "work\nallow\n2\n/exit\nyes\n"
	for _, tc := range []struct {
		name, marker, input, received string
		attached, history             bool
	}{
		{"list", "1. demo", work, "", false, false},
		{"selection", "输入序号", work, "", false, false},
		{"attachment", "本地接管", work, "", true, false},
		{"task", "> ", work, "", true, true},
		{"approval details", "operation", work, "work", true, true},
		{"approval prompt", "输入 allow", work, "work", true, true},
		{"question", "pick", work, "work allow", true, true},
		{"option", "2. two", work, "work allow", true, true},
		{"question prompt", "输入选项", work, "work allow", true, true},
		{"exit", "交还到 app · team · login？后续回答", "/exit\nyes\n", "", true, true},
		{"handoff", "交还到 app · team · login？后续回答", "/handoff\nyes\n", "", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := &observedControl{controlFixture: &controlFixture{
				view:     service.View{ID: "uid", Project: "app", Name: "login", Chat: "team", Dir: t.TempDir()},
				released: make(chan bool, 1),
			}}
			/* Inspect the server only after startControlFixture's cleanup joins its workers. */
			t.Cleanup(func() {
				if got := strings.Join(h.received, " "); got != tc.received {
					t.Errorf("host received %q, want %q", got, tc.received)
				}
				select {
				case returned := <-h.released:
					if !tc.attached || returned {
						t.Errorf("unexpected release, handoff=%v", returned)
					}
				default:
					if tc.attached {
						t.Error("disconnect did not leave the session paused")
					}
				}
			})
			home := startControlFixture(t, h)
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			out := &failedControlOutput{marker: tc.marker}
			err := serviceClient(ctx, home, []string{"sessions"}, strings.NewReader("1\n"+tc.input), out)
			if !errors.Is(err, io.ErrClosedPipe) || strings.Contains(out.shown.String(), "saved history") != tc.history {
				t.Fatalf("error %v, displayed %q", err, out.shown.String())
			}
		})
	}
}

/* TestControlExpiredPrompt renders a terminal outcome without waiting for a late approval. */
func TestControlExpiredPrompt(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	a, b := net.Pipe()
	client, server := newControlConn(ctx, a), newControlConn(ctx, b)
	defer client.Close()
	defer server.Close()
	lines := make(chan string, 4)
	lines <- "work"
	output, writer := io.Pipe()
	defer output.Close()
	term := controlTerminal{output: writer, lines: lines}
	done := make(chan error, 1)
	go func() { defer writer.Close(); done <- term.run(ctx, client, service.View{}, controlEndpoint{}) }()
	printed := make(chan struct{})
	go func() {
		buf := make([]byte, 2048)
		for {
			n, err := output.Read(buf)
			if strings.Contains(string(buf[:n]), "EXPIRED") {
				close(printed)
			}
			if err != nil {
				return
			}
		}
	}()
	if first, err := server.receive(); err != nil || first.Kind != "prompt" {
		t.Fatal("missing history")
	}
	if err := server.send(controlFrame{Kind: "result"}); err != nil {
		t.Fatal(err)
	}
	if work, err := server.receive(); err != nil || work.Text != "work" {
		t.Fatal("missing task")
	}
	if err := server.send(controlFrame{Kind: "event", ID: "ask", Event: service.Message{Kind: "approval", Text: "approve?"}}); err != nil {
		t.Fatal(err)
	}
	if err := server.send(controlFrame{Kind: "result", Text: "EXPIRED"}); err != nil {
		t.Fatalf("terminal result blocked behind human answer: %v", err)
	}
	select {
	case <-printed:
	case <-ctx.Done():
		t.Fatal("timeout was not rendered")
	}
	lines <- "allow"
	lines <- ""
	lines <- "/exit"
	lines <- "no"
	if req, err := server.receive(); err != nil || req.Kind != "pause" {
		t.Fatalf("submitted stale reply as %q: %v", req.Kind, err)
	}
	if err := server.send(controlFrame{Kind: "released"}); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
