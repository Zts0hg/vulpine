package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Zts0hg/vulpine/internal/service"
)

/* openControl authenticates a new connection before sending a session identifier. */
func openControl(ctx context.Context, e controlEndpoint) (*controlConn, error) {
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp4", e.address())
	if err != nil {
		return nil, err
	}
	client := newControlConn(ctx, conn)
	if err := client.authenticate(e, "client", "server"); err != nil {
		client.Close()
		return nil, err
	}
	return client, nil
}

/* listControlled queries live state independently of any previous controller connection. */
func listControlled(ctx context.Context, e controlEndpoint) ([]service.View, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	c, err := openControl(ctx, e)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	if err := c.send(controlFrame{Kind: "list"}); err != nil {
		return nil, err
	}
	result, err := c.receive()
	if err != nil {
		return nil, err
	}
	if result.Kind != "list" {
		return nil, errors.New("invalid session list")
	}
	return result.Views, nil
}

/* runServiceClient starts the terminal client without opening a second session writer. */
func runServiceClient(ctx context.Context, home string, args []string) error {
	return serviceClient(ctx, home, args, os.Stdin, os.Stdout)
}

/* controlTerminal reads one line per prompt, including piped input for scripts. */
type controlTerminal struct {
	output io.Writer
	lines  chan string
}

/* terminalText renders control codes visibly without changing the underlying session or answer. */
func terminalText(text string, multiline bool) string {
	var out strings.Builder
	start := 0
	for i, r := range text {
		if r == '\n' && multiline {
			continue
		}
		if !unicode.IsControl(r) && !unicode.Is(unicode.Bidi_Control, r) && r != '\u2028' && r != '\u2029' {
			continue
		}
		out.WriteString(text[start:i])
		quoted := strconv.QuoteRune(r)
		out.WriteString(quoted[1 : len(quoted)-1])
		start = i + utf8.RuneLen(r)
	}
	if start == 0 {
		return text
	}
	out.WriteString(text[start:])
	return out.String()
}

/* terminalField keeps names and numbered choices on one line. */
func terminalField(text string) string {
	// Local directory entries may contain raw bytes outside UTF-8.
	if !utf8.ValidString(text) {
		return strconv.Quote(text)
	}
	return terminalText(text, false)
}

/* write requires complete output before buffered input can authorize an action. */
func (t *controlTerminal) write(text string) error {
	text = terminalText(text, true)
	n, err := t.output.Write([]byte(text))
	if err == nil && n != len(text) {
		return io.ErrShortWrite
	}
	return err
}

/* next returns a line or indicates that the operator has disconnected. */
func (t *controlTerminal) next(ctx context.Context) (string, bool) {
	select {
	case <-ctx.Done():
		return "", false
	case s, ok := <-t.lines:
		return s, ok
	}
}

/* serviceClient resolves a unique session across all running package services. */
func serviceClient(ctx context.Context, home string, args []string, input io.Reader, output io.Writer) error {
	var id string
	switch {
	case len(args) == 1 && args[0] == "sessions":
	case len(args) == 2 && args[0] == "takeover" && args[1] != "":
		id = args[1]
	default:
		return errors.New("usage: vulpine service sessions | takeover <session-id>")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	root := filepath.Join(home, ".vulpine", "services")
	entries, err := os.ReadDir(root)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	type choice struct {
		endpoint controlEndpoint
		view     service.View
	}
	term := &controlTerminal{output: output, lines: make(chan string)}
	var choices []choice
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		e, err := readControlEndpoint(filepath.Join(root, entry.Name()))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			if err := term.write(fmt.Sprintf("无法读取服务 %s 的本地控制记录。\n", terminalField(entry.Name()))); err != nil {
				return err
			}
			continue
		}
		views, err := listControlled(ctx, e)
		if err != nil {
			if err := term.write(fmt.Sprintf("服务 %s 暂不可用。\n", terminalField(entry.Name()))); err != nil {
				return err
			}
			continue
		}
		for _, v := range views {
			if id != "" && v.ID != id {
				continue
			}
			choices = append(choices, choice{e, v})
			if id == "" {
				row := fmt.Sprintf("%d. %s · %s · %s · %s · %s [%s] %s\n", len(choices), terminalField(entry.Name()), terminalField(v.Project), terminalField(v.Chat), terminalField(v.Name), terminalField(v.ID), terminalField(v.State), terminalField(v.Dir))
				if err := term.write(row); err != nil {
					return err
				}
			}
		}
	}
	if len(choices) == 0 && id == "" {
		return term.write("没有可用会话。\n")
	}
	if id != "" && len(choices) != 1 {
		return errors.New("未找到唯一的服务会话，请执行 vulpine service sessions 检查状态")
	}
	if id == "" {
		if err := term.write("输入序号接管，回车退出 > "); err != nil {
			return err
		}
	}
	go func() {
		defer close(term.lines)
		scan := bufio.NewScanner(input)
		scan.Buffer(nil, 1<<20)
		for scan.Scan() {
			select {
			case term.lines <- strings.TrimSpace(scan.Text()):
			case <-ctx.Done():
				return
			}
		}
	}()
	selected := 0
	if id == "" {
		s, ok := term.next(ctx)
		if !ok || s == "" {
			return nil
		}
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > len(choices) {
			return errors.New("会话序号无效")
		}
		selected = n - 1
	}
	chosen := choices[selected]
	c, err := openControl(ctx, chosen.endpoint)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.send(controlFrame{Kind: "takeover", ID: chosen.view.ID}); err != nil {
		return err
	}
	resp, err := c.receive()
	if err != nil {
		return err
	}
	if resp.Kind == "waiting" {
		if err := term.write(resp.Text + "\n"); err != nil {
			return err
		}
		resp, err = term.waitForControl(ctx, c)
		if err != nil {
			return err
		}
		if resp.Kind == "withdrawn" {
			return term.write("已撤回接管。\n")
		}
	}
	if resp.Kind != "attached" || len(resp.Views) != 1 || resp.Views[0].ID != chosen.view.ID {
		return errors.New("服务未确认接管")
	}
	v := resp.Views[0]
	old, err := os.Getwd()
	if err != nil {
		return err
	}
	if err := os.Chdir(v.Dir); err != nil {
		return errors.New(terminalField(err.Error()))
	}
	defer os.Chdir(old)
	header := fmt.Sprintf("本地接管 %s · %s · %s [%s] %s\n输入 /handoff 交还，/exit 退出。\n", terminalField(v.Project), terminalField(v.Chat), terminalField(v.Name), terminalField(v.ID), terminalField(v.Dir))
	if err := term.write(header); err != nil {
		return err
	}
	return term.run(ctx, c, v, chosen.endpoint)
}

/* controlReply carries the next frame while the terminal can still accept input. */
type controlReply struct {
	f   controlFrame
	err error
}

/* nextFrame permits one read at a time, including while a human reply is pending. */
func (c *controlConn) nextFrame() <-chan controlReply {
	reply := make(chan controlReply, 1)
	go func() { f, err := c.receive(); reply <- controlReply{f, err} }()
	return reply
}

/* waitForControl permits withdrawal while the service drains the current queue. */
func (t *controlTerminal) waitForControl(ctx context.Context, c *controlConn) (controlFrame, error) {
	reply := c.nextFrame()
	for {
		select {
		case <-ctx.Done():
			return controlFrame{}, ctx.Err()
		case result := <-reply:
			return result.f, result.err
		case line, ok := <-t.lines:
			if ok && line != "/withdraw" && line != "撤回接管" {
				if err := t.write("等待中的输入不会执行。输入 /withdraw 撤回接管。\n"); err != nil {
					return controlFrame{}, err
				}
				continue
			}
			if err := c.send(controlFrame{Kind: "withdraw"}); err != nil {
				return controlFrame{}, err
			}
			result := <-reply
			return result.f, result.err
		}
	}
}

/* run requests the saved transcript first and sends only explicit operator tasks. */
func (t *controlTerminal) run(ctx context.Context, c *controlConn, v service.View, e controlEndpoint) error {
	text := ""
	for {
		if err := c.send(controlFrame{Kind: "prompt", Text: text}); err != nil {
			return err
		}
		if err := t.readResult(ctx, c); err != nil {
			return err
		}
		for {
			if err := t.write("> "); err != nil {
				return err
			}
			line, ok := t.next(ctx)
			if ok && line == "" {
				continue
			}
			if line == "/withdraw" || line == "撤回接管" {
				if err := t.write("已完成接管，输入 /handoff 可交还。\n"); err != nil {
					return err
				}
				continue
			}
			if !ok || line == "/exit" || line == "/handoff" {
				disclosure := fmt.Sprintf("交还到 %s · %s · %s？后续回答可能引用本地讨论。输入 yes 确认，默认保持暂停 [y/N] ", terminalField(v.Project), terminalField(v.Chat), terminalField(v.Name))
				if err := t.write(disclosure); err != nil {
					return err
				}
				answer, _ := t.next(ctx)
				handoff := affirmative(answer)
				if line == "/handoff" && !handoff {
					if err := t.write("保持本地接管。\n"); err != nil {
						return err
					}
					continue
				}
				kind := "pause"
				if handoff {
					kind = "handoff"
				}
				if err := c.send(controlFrame{Kind: kind}); err != nil {
					return err
				}
				ack, err := c.receive()
				if err != nil || ack.Kind != "released" {
					views, _ := listControlled(ctx, e)
					for _, current := range views {
						if current.ID == v.ID {
							return fmt.Errorf("未收到交还确认，服务报告当前状态为 %s", terminalField(current.State))
						}
					}
					return errors.New("未收到交还确认，请检查服务状态")
				}
				if handoff {
					return t.write("已交还，服务已恢复。\n")
				}
				return t.write("保持暂停，可在本地重新接管。\n")
			}
			text = line
			break
		}
	}
}

/* affirmative accepts only an explicit affirmative answer. */
func affirmative(s string) bool {
	switch strings.ToLower(s) {
	case "y", "yes", "是", "确认", "交还":
		return true
	}
	return false
}

/* readResult continues to consume server notifications during a human wait. */
func (t *controlTerminal) readResult(ctx context.Context, c *controlConn) error {
	var pending controlFrame
	var answers <-chan string
	reply := c.nextFrame()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case line, ok := <-answers:
			if !ok {
				return io.EOF
			}
			if err := c.send(localAnswer(pending, line)); err != nil {
				return err
			}
			answers = nil
			pending = controlFrame{}
		case r := <-reply:
			if r.err != nil {
				return r.err
			}
			f := r.f
			switch f.Kind {
			case "result_part":
				answers = nil
				if err := t.write(f.Text); err != nil {
					return err
				}
			case "result":
				if err := t.write(f.Text + "\n"); err != nil {
					return err
				}
				if pending.Kind != "" {
					if err := t.write("答复请求已失效。按回车继续，其他输入将被忽略。\n"); err != nil {
						return err
					}
					for {
						line, ok := t.next(ctx)
						if !ok || line == "" {
							break
						}
					}
				}
				return nil
			case "event":
				if err := t.showEvent(f); err != nil {
					return err
				}
				if f.Event.Kind != "progress" {
					if pending.Kind != "" {
						return errors.New("overlapping local questions")
					}
					answers = t.lines
					pending = f
				}
			default:
				return errors.New("invalid local interaction")
			}
			reply = c.nextFrame()
		}
	}
}

/* showEvent displays progress or one decision prompt without blocking server messages. */
func (t *controlTerminal) showEvent(f controlFrame) error {
	m := f.Event
	if err := t.write(m.Text + "\n"); err != nil {
		return err
	}
	switch m.Kind {
	case "progress":
		return nil
	case "approval":
		return t.write("输入 allow 仅批准本次，或 deny [理由] 拒绝 > ")
	case "question":
		if len(m.Options) == 0 {
			return t.write("输入回答 > ")
		}
		for i, item := range m.Options {
			if err := t.write(fmt.Sprintf("%d. %s\n", i+1, terminalField(item))); err != nil {
				return err
			}
		}
		return t.write("输入选项序号或文字 > ")
	default:
		return errors.New("unsupported local interaction")
	}
}

/* localAnswer correlates a decision to the request that displayed the prompt. */
func localAnswer(f controlFrame, s string) controlFrame {
	m := f.Event
	answer := controlFrame{ID: f.ID}
	if m.Kind == "approval" {
		answer.Kind = "deny"
		if s == "allow" || s == "仅允许本次" {
			answer.Kind = "allow"
		} else {
			answer.Text = strings.TrimSpace(strings.TrimPrefix(s, "deny"))
		}
	} else {
		answer.Kind = "answer"
		if n, err := strconv.Atoi(s); err == nil && n >= 1 && n <= len(m.Options) {
			s = m.Options[n-1]
		}
		answer.Text = s
	}
	return answer
}
