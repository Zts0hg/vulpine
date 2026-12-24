package service

import (
	"context"
	"crypto/rand"
	"errors"
	"slices"
	"strings"
)

func (c *Coordinator) view(r *Session) View {
	v := View{ID: r.ID, Project: r.Project, Name: r.Name, Chat: r.Chat, State: r.Control, Dir: r.Dir}
	if r.Archived {
		v.State = "archived"
	}
	for _, m := range c.s.Pending {
		if m.Session == r.ID {
			v.Pending++
		}
	}
	return v
}

/* List shows metadata without disclosing controller credentials. */
func (c *Coordinator) List() []View {
	c.mu.Lock()
	defer c.mu.Unlock()
	var views []View
	for _, r := range c.s.Sessions {
		if !r.Archived {
			views = append(views, c.view(r))
		}
	}
	slices.SortFunc(views, func(a, b View) int { return strings.Compare(a.ID, b.ID) })
	return views
}

/* controlNotice always addresses the conversation that owns the session. */
func (r *Session) controlNotice(text string) Message {
	return r.reply(Message{Chat: r.Chat, User: r.Owner, Project: r.Project, Group: r.Group}, text)
}

/* clearControlNotices retires prior ownership updates without affecting task results. */
func (c *Coordinator) clearControlNotices(session string) {
	for id, m := range c.s.Notices {
		if m.Session == session && m.Kind == "notice" {
			delete(c.s.Notices, id)
			if retry := c.retries[id]; retry != nil && retry.timer != nil {
				retry.timer.Stop()
			}
			delete(c.retries, id)
		}
	}
}

/* announce persists only the latest ownership state alongside its transition. */
func (c *Coordinator) announce(r *Session, text string) error {
	c.clearControlNotices(r.ID)
	m := r.controlNotice(text)
	c.s.Notices[m.ID] = m
	if err := c.persist(); err != nil {
		return err
	}
	c.send(m)
	return nil
}

/* Takeover pauses intake immediately and waits for admitted work to drain. */
func (c *Coordinator) Takeover(ctx context.Context, id string) (View, error) {
	return c.TakeoverWithProgress(ctx, id, nil)
}

/* TakeoverWithProgress reports the actual pending count with admissions paused. */
func (c *Coordinator) TakeoverWithProgress(ctx context.Context, id string, waiting func(int) error) (View, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	r := c.s.Sessions[id]
	if err := ctx.Err(); err != nil {
		return View{}, err
	}
	if c.stopped || r == nil || r.Archived || r.Control == "draining" || c.leases[id] != "" || c.local[id] != nil {
		return View{}, errors.New("会话不存在、不可用或已有接管请求")
	}
	if r.Control == "local" {
		if err := c.checkTransfer(ctx, r, false); err != nil {
			return View{}, err
		}
	} else {
		r.Control = "draining"
		if e := c.announce(r, "已暂停接收新任务，等待现有任务结束。"); e != nil {
			return View{}, e
		}
		var waitErr error
		pending := c.view(r).Pending
		if pending > 0 && waiting != nil {
			c.mu.Unlock()
			waitErr = waiting(pending)
			c.mu.Lock()
		}
		for waitErr == nil && c.s.busy(id) && ctx.Err() == nil && !c.stopped {
			changed := c.changed
			c.mu.Unlock()
			select {
			case <-changed:
			case <-ctx.Done():
			}
			c.mu.Lock()
		}
		if waitErr == nil && !c.stopped && ctx.Err() == nil {
			waitErr = c.checkTransfer(ctx, r, false)
		}
		if ctx.Err() != nil || c.stopped || waitErr != nil {
			r.Control = "remote"
			if e := c.announce(r, "已撤回接管。"); e != nil {
				return View{}, e
			}
			if waitErr != nil {
				return View{}, waitErr
			}
			return View{}, context.Canceled
		}
	}
	r.Control = "local"
	if e := c.announce(r, "已由本地接管，暂不接收任务。"); e != nil {
		return View{}, e
	}
	v := c.view(r)
	v.Token = rand.Text()
	c.leases[id] = v.Token
	return v, nil
}

/* terminalTask uses the common queue but keeps all responses off the channel. */
type terminalTask struct {
	respond Interact
	done    chan Message
}

/* Local executes only for the confirmed controller, sending no channel events. */
func (c *Coordinator) Local(ctx context.Context, id, token, text string, interact Interact) (string, error) {
	c.mu.Lock()
	if c.stopped || token == "" || c.leases[id] != token || c.local[id] != nil {
		c.mu.Unlock()
		return "", errors.New("本地会话不可用")
	}
	ctx, cancel := context.WithCancel(ctx)
	c.local[id] = cancel
	c.wg.Add(1)
	r := *c.s.Sessions[id]
	c.mu.Unlock()
	defer func() { cancel(); c.mu.Lock(); delete(c.local, id); c.mu.Unlock(); c.wg.Done() }()
	var warning string
	if text == "" && r.LocalMCPUncertain {
		warning = "\n" + mcpWarning
	}
	if !c.s.valid(ctx, &r) {
		return warning, errors.New("工作目录不可用")
	}
	if text == "" {
		history, err := c.run(ctx, r, text, interact)
		return history + warning, err
	}
	call := &terminalTask{respond: interact, done: make(chan Message, 1)}
	c.mu.Lock()
	if c.stopped || ctx.Err() != nil {
		c.mu.Unlock()
		return "", context.Canceled
	}
	/* History and result delivery can both be interrupted. The terminal
	   accepts a new prompt or handoff only after displaying the warning. */
	if r.LocalMCPUncertain {
		c.s.Sessions[id].LocalMCPUncertain = false
		if err := c.persist(); err != nil {
			c.mu.Unlock()
			return "", err
		}
	}
	runCtx, stopRun := context.WithCancel(ctx)
	defer stopRun()
	j := &job{session: r, prompt: text, terminal: call, ctx: runCtx, cancel: stopRun, remaining: c.runTime}
	c.queue = append(c.queue, j)
	c.arm(j, c.queueTime, "排队超时，未执行。")
	c.schedule()
	c.mu.Unlock()
	select {
	case result := <-call.done:
		if result.State != "completed" {
			return "", errors.New(result.Text)
		}
		return result.Text, nil
	case <-ctx.Done():
		c.mu.Lock()
		c.remove(j, "cancelled", "本地任务已取消。")
		c.mu.Unlock()
		<-call.done
		return "", ctx.Err()
	}
}

/*
checkTransfer reserves the session during worktree and history checks. Both
controllers remain excluded until the caller commits or rejects the transfer
under the same lock. Shutdown cancels validation just like a local operation.
*/
func (c *Coordinator) checkTransfer(ctx context.Context, r *Session, handoff bool) error {
	snapshot := *r
	ctx, cancel := context.WithCancel(ctx)
	c.local[r.ID] = cancel
	defer func() { delete(c.local, r.ID); cancel() }()
	c.mu.Unlock()
	valid := c.s.valid(ctx, &snapshot)
	var err error
	if valid && handoff && c.check != nil {
		err = c.check(ctx, snapshot)
	}
	c.mu.Lock()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if !valid {
		if handoff {
			return errors.New("工作目录已更改，无法交还")
		}
		return errors.New("工作目录已更改，无法接管")
	}
	return err
}

/* Release detaches the terminal, returning control only on explicit consent. */
func (c *Coordinator) Release(id, token string, handoff bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if token == "" || c.leases[id] != token || c.local[id] != nil {
		return errors.New("当前会话仍在运行或未由你接管")
	}
	r := c.s.Sessions[id]
	if handoff {
		if c.stopped {
			return errors.New("服务已停止，无法交还")
		}
		if err := c.checkTransfer(context.Background(), r, true); err != nil {
			return err
		}
		r.Control = "remote"
		r.LocalMCPUncertain = false
		if err := c.announce(r, "已恢复，可继续。"); err != nil {
			r.Control = "local"
			return err
		}
	}
	delete(c.leases, id)
	return nil
}
