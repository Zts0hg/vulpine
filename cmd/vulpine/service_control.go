package main

import (
	"bufio"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Zts0hg/vulpine/internal/service"
)

/* controlHost coordinates all session state and grants exclusive writer tokens. */
type controlHost interface {
	List() []service.View
	TakeoverWithProgress(context.Context, string, func(int) error) (service.View, error)
	Local(context.Context, string, string, string, service.Interact) (string, error)
	Release(string, string, bool) error
}

/* controlEndpoint is private to the service owner, rotated for each start. */
type controlEndpoint struct {
	Port int
	Key  string
}

/* address never dials a remote address from a stored record. */
func (e controlEndpoint) address() string { return "127.0.0.1:" + strconv.Itoa(e.Port) }

/* writeControlEndpoint publishes a complete record after the service starts listening. */
func writeControlEndpoint(dir string, e controlEndpoint) error {
	raw, err := json.Marshal(e)
	if err != nil {
		return err
	}
	raw, err = protectControl(raw, true)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".control-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(raw)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, "control.json"))
}

/* readControlEndpoint reads only the current account's private endpoint. */
func readControlEndpoint(dir string) (e controlEndpoint, err error) {
	if err := checkControlPath(dir, true); err != nil {
		return e, err
	}
	name := filepath.Join(dir, "control.json")
	if err := checkControlPath(name, false); err != nil {
		return e, err
	}
	f, err := os.Open(name)
	if err != nil {
		return e, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 4096))
	if err != nil {
		return e, err
	}
	data, err = protectControl(data, false)
	if err != nil {
		return e, err
	}
	if json.Unmarshal(data, &e) != nil || e.Port < 1 || e.Port > 65535 || e.Key == "" {
		return e, errors.New("invalid local control record")
	}
	return e, nil
}

/* controlFrame binds local actions to a single authenticated connection. */
type controlFrame struct {
	Kind, ID, Text, Error string
	Views                 []service.View
	Event                 service.Message
}

/* controlConn serializes updates from progress and human interactions. */
type controlConn struct {
	net.Conn
	input    *bufio.Scanner
	mu       sync.Mutex
	writeErr error
}

/* newControlConn ties transport lifetime to its owner, including blocked reads. */
func newControlConn(ctx context.Context, c net.Conn) *controlConn {
	context.AfterFunc(ctx, func() { c.Close() })
	scan := bufio.NewScanner(c)
	scan.Buffer(nil, 16<<20)
	scan.Split(func(data []byte, atEOF bool) (int, []byte, error) {
		advance, line, err := bufio.ScanLines(data, atEOF)
		if atEOF && advance > 0 && data[advance-1] != '\n' {
			return 0, nil, io.ErrUnexpectedEOF
		}
		return advance, line, err
	})
	return &controlConn{Conn: c, input: scan}
}

/*
send ends the connection on the first failed write. Even an error frame
would corrupt the stream if the previous line was only partly sent.
*/
func (c *controlConn) send(f controlFrame) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.writeErr != nil {
		return c.writeErr
	}
	data, err := json.Marshal(f)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err = c.SetWriteDeadline(time.Now().Add(5 * time.Second)); err == nil {
		var n int
		n, err = c.Write(data)
		if err == nil && n != len(data) {
			err = io.ErrShortWrite
		}
	}
	if err != nil {
		c.writeErr = err
		c.Close()
	}
	return err
}

/* sendResult bounds each timed write even when JSON escaping expands the text sixfold. */
func (c *controlConn) sendResult(text string) error {
	const chunk = 64 << 10
	for len(text) > chunk {
		end := chunk
		for end > 0 && !utf8.RuneStart(text[end]) {
			end--
		}
		if end == 0 {
			return errors.New("invalid local result encoding")
		}
		if err := c.send(controlFrame{Kind: "result_part", Text: text[:end]}); err != nil {
			return err
		}
		text = text[end:]
	}
	return c.send(controlFrame{Kind: "result", Text: text})
}

/* receive accepts one bounded JSON line. */
func (c *controlConn) receive() (controlFrame, error) {
	var f controlFrame
	if !c.input.Scan() {
		if err := c.input.Err(); err != nil {
			return f, err
		}
		return f, io.EOF
	}
	if err := json.Unmarshal(c.input.Bytes(), &f); err != nil {
		return f, err
	}
	if f.Error != "" {
		return f, errors.New(f.Error)
	}
	return f, nil
}

/* proof authenticates fresh peer challenges without transmitting the saved capability. */
func (e controlEndpoint) proof(role, nonce string) string {
	mac := hmac.New(sha256.New, []byte(e.Key))
	mac.Write([]byte(role + ":" + nonce))
	return hex.EncodeToString(mac.Sum(nil))
}

/* authenticate checks both ends before exchanging any session details. */
func (c *controlConn) authenticate(e controlEndpoint, role, peer string) error {
	c.SetDeadline(time.Now().Add(3 * time.Second))
	nonce := rand.Text()
	if err := c.send(controlFrame{Kind: "challenge", ID: nonce}); err != nil {
		return err
	}
	challenge, err := c.receive()
	if err != nil || challenge.Kind != "challenge" || challenge.ID == "" {
		return errors.New("local control challenge failed")
	}
	if err := c.send(controlFrame{Kind: "proof", ID: e.proof(role, challenge.ID)}); err != nil {
		return err
	}
	proof, err := c.receive()
	if err != nil || proof.Kind != "proof" || !hmac.Equal([]byte(proof.ID), []byte(e.proof(peer, nonce))) {
		return errors.New("local control authentication failed")
	}
	return c.SetDeadline(time.Time{})
}

/* startServiceControl serves authenticated clients while the caller holds the service lock. */
func startServiceControl(ctx context.Context, dir string, host controlHost) (func(), error) {
	if err := checkControlPath(dir, true); err != nil {
		return nil, err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	endpoint := controlEndpoint{Port: listener.Addr().(*net.TCPAddr).Port, Key: rand.Text()}
	if err := writeControlEndpoint(dir, endpoint); err != nil {
		listener.Close()
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	context.AfterFunc(ctx, func() { listener.Close() })
	var wg sync.WaitGroup
	wg.Go(func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			wg.Go(func() {
				client, closeClient := context.WithCancel(ctx)
				defer closeClient()
				c := newControlConn(client, conn)
				defer c.Close()
				if c.authenticate(endpoint, "server", "client") != nil {
					return
				}
				if err := serveControl(client, c, host); err != nil {
					c.send(controlFrame{Error: err.Error()})
				}
			})
		}
	})
	return sync.OnceFunc(func() {
		cancel()
		listener.Close()
		wg.Wait()
		os.Remove(filepath.Join(dir, "control.json"))
	}), nil
}

/* serveControl cancels work on EOF and detaches the writer only after the run settles. */
func serveControl(ctx context.Context, c *controlConn, h controlHost) error {
	first, err := c.receive()
	if err != nil {
		return err
	}
	if first.Kind == "list" {
		return c.send(controlFrame{Kind: "list", Views: h.List()})
	}
	if first.Kind != "takeover" || first.ID == "" {
		return errors.New("expected list or takeover")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	requests := make(chan controlFrame)
	go func() {
		defer cancel()
		for {
			f, err := c.receive()
			if err != nil || f.Kind == "withdraw" {
				return
			}
			select {
			case requests <- f:
			case <-ctx.Done():
				return
			}
		}
	}()
	/* The coordinator reports the admitted queue under its lock. Keep socket I/O outside it. */
	waiting := make(chan int, 1)
	notified := make(chan error, 1)
	go func() {
		defer close(notified)
		if count, ok := <-waiting; ok {
			err := c.send(controlFrame{Kind: "waiting", Text: fmt.Sprintf("已暂停接收新任务，等待现有 %d 项任务结束。输入 /withdraw 撤回接管。", count)})
			if err != nil {
				cancel()
			}
			notified <- err
		}
	}()
	v, err := h.TakeoverWithProgress(ctx, first.ID, func(count int) error {
		waiting <- count
		return nil
	})
	close(waiting)
	notificationErr := <-notified
	if errors.Is(err, context.Canceled) {
		return c.send(controlFrame{Kind: "withdrawn"})
	}
	if err != nil {
		return err
	}
	token := v.Token
	v.Token = ""
	defer func() {
		if token != "" {
			h.Release(v.ID, token, false)
		}
	}()
	if notificationErr != nil {
		return notificationErr
	}
	if err := c.send(controlFrame{Kind: "attached", Views: []service.View{v}}); err != nil {
		return err
	}
	interact := func(wait context.Context, m service.Message) (service.Message, error) {
		id := rand.Text()
		if err := c.send(controlFrame{Kind: "event", ID: id, Event: m}); err != nil {
			return service.Message{}, err
		}
		if m.Kind == "progress" {
			return service.Message{}, nil
		}
		select {
		case <-ctx.Done():
			return service.Message{}, ctx.Err()
		case <-wait.Done():
			return service.Message{}, wait.Err()
		case answer := <-requests:
			if err := wait.Err(); err != nil {
				return service.Message{}, err
			}
			if answer.ID != id || (m.Kind == "approval" && answer.Kind != "allow" && answer.Kind != "deny") || (m.Kind == "question" && answer.Kind != "answer") {
				return service.Message{}, errors.New("response does not match active local request")
			}
			return service.Message{Op: answer.Kind, Text: answer.Text, Request: m.Request}, nil
		}
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case req := <-requests:
			switch req.Kind {
			case "handoff", "pause":
				if err := h.Release(v.ID, token, req.Kind == "handoff"); err != nil {
					return err
				}
				token = ""
				return c.send(controlFrame{Kind: "released"})
			case "prompt":
				text, runErr := h.Local(ctx, v.ID, token, req.Text, interact)
				if runErr != nil {
					text += "\n" + runErr.Error()
				}
				if err := c.sendResult(text); err != nil {
					return err
				}
			case "allow", "deny", "answer":
				/* A timed-out request can race its response. Never apply it outside its wait. */
				continue
			default:
				return errors.New("unknown local command")
			}
		}
	}
}
