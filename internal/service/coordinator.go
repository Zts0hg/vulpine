package service

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"
)

const pendingMCPUncertain = "mcp_uncertain"

const mcpWarning = "外部 MCP 操作效果未确认，请检查后再继续。"

/* Interact reports progress or obtains the response to one assessed call. */
type Interact func(context.Context, Message) (Message, error)

/* Runner executes in the session worktree. Empty local input retrieves history. */
type Runner func(context.Context, Session, string, Interact) (string, error)

/* job holds a single admission across queued, running and waiting phases. */
type job struct {
	base              Message
	session           Session
	prompt            string
	ctx               context.Context
	cancel            context.CancelFunc
	clock             *time.Timer
	clockMu           sync.Mutex
	generation        int
	terminal          *terminalTask
	remaining         time.Duration
	began             time.Time
	waiting           Message
	response          chan Message
	deadline          time.Time
	deadlineReason    string
	lastTool          string
	uncertainMCP      bool
	stopState, reason string
	prompts           sync.Mutex
}

/* Coordinator serializes admissions and state changes while runners execute independently. */
type Coordinator struct {
	mu                           sync.Mutex
	wg                           sync.WaitGroup
	s                            *store
	check                        func(context.Context, Session) error
	run                          Runner
	send                         func(Message)
	admissions                   []admission
	intake                       context.Context
	stopIntake                   context.CancelFunc
	queue                        []*job
	active                       map[string]*job
	leases                       map[string]string
	local                        map[string]context.CancelFunc
	changed                      chan struct{}
	limit                        int
	queueTime, runTime, waitTime time.Duration
	stopped                      bool
	err                          error
	failed                       chan error
	retries                      map[string]*deliveryRetry
	recovery                     []string
	replaying                    map[string]bool
}

/*
Open recovers a private application directory and its sibling publication marker
under the locked service directory before accepting any input.
*/
func Open(dir string, cfg Config, run Runner, send func(Message), check func(context.Context, Session) error) (*Coordinator, error) {
	s, e := openStore(dir, cfg)
	if e != nil {
		return nil, e
	}
	c := New(s, run, send)
	c.check = check
	c.replaying = make(map[string]bool)
	for id := range s.Notices {
		c.recovery = append(c.recovery, id)
	}
	c.pumpRecovery()
	return c, nil
}

/* pumpRecovery keeps initial replay within a receipt-driven window smaller than either pipe buffer. */
func (c *Coordinator) pumpRecovery() {
	const window = 16
	for !c.stopped && len(c.replaying) < window && len(c.recovery) > 0 {
		id := c.recovery[0]
		c.recovery = c.recovery[1:]
		if m, ok := c.s.Notices[id]; ok {
			c.replaying[id] = true
			c.send(m)
		}
	}
}

func budget(n int) time.Duration {
	if n == 0 {
		return 30 * time.Minute
	}
	return time.Duration(n) * time.Second
}

/* New binds an exclusively held metadata store to the execution and output adapters. */
func New(s *store, run Runner, send func(Message)) *Coordinator {
	limit := s.cfg.Concurrency
	if limit == 0 {
		limit = 4
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Coordinator{
		intake: ctx, stopIntake: cancel,
		s: s, run: run, send: send, limit: limit,
		failed: make(chan error, 1), changed: make(chan struct{}),
		active: map[string]*job{}, local: map[string]context.CancelFunc{},
		leases: map[string]string{}, retries: map[string]*deliveryRetry{},
		queueTime: budget(s.cfg.QueueSeconds), runTime: budget(s.cfg.RunSeconds),
		waitTime: budget(s.cfg.WaitSeconds),
	}
}

/* signal wakes waiters after a state transition while holding the coordinator lock. */
func (c *Coordinator) signal() {
	close(c.changed)
	c.changed = make(chan struct{})
}

/* Failed reports the first storage failure even when no further input arrives. */
func (c *Coordinator) Failed() <-chan error { return c.failed }

/* persist stops all work on the first write failure to prevent diverging ownership. */
func (c *Coordinator) persist() error {
	if c.err == nil {
		c.err = c.s.save()
		if c.err != nil {
			c.failed <- c.err
		}
	}
	c.signal()
	if c.err != nil {
		c.halt()
	}
	return c.err
}

/* deliveryRetry limits repeated network failures independently for each durable result. */
type deliveryRetry struct {
	delay time.Duration
	timer *time.Timer
}

/* retryResult schedules only the original notification. An approval is never retried. */
func (c *Coordinator) retryResult(id string) {
	if c.stopped {
		return
	}
	retry := c.retries[id]
	if retry == nil {
		retry = &deliveryRetry{delay: 5 * time.Second}
		c.retries[id] = retry
	}
	if retry.timer != nil {
		return
	}
	retry.timer = time.AfterFunc(retry.delay, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		retry.timer = nil
		if m, ok := c.s.Notices[id]; ok && !c.stopped {
			c.send(m)
		}
	})
	retry.delay = min(2*retry.delay, 5*time.Minute)
}

/* admission retains wire order for ordinary inputs and private access updates. */
type admission struct {
	message Message
	done    chan struct{}
	paused  []string
}

/*
Dispatch queues ordinary inputs for one worker. Actions and receipts act on
already published tasks and must not wait for unrelated Git operations.
*/
func (c *Coordinator) Dispatch(m Message) error { return c.input(m, false) }

/* Input waits for the admission decision before returning to a synchronous caller. */
func (c *Coordinator) Input(m Message) error { return c.input(m, true) }

func (c *Coordinator) input(m Message, wait bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil {
		return c.err
	}
	if m.Validate() != nil {
		return errors.New("invalid service input")
	}
	if m.Kind == "resolve" {
		c.ackRoute(m)
		return nil
	}
	if m.Kind == "receipt" {
		if c.replaying[m.ID] {
			delete(c.replaying, m.ID)
			defer c.pumpRecovery()
		}
		if _, ok := c.s.Notices[m.ID]; ok {
			if m.Error != "" {
				c.retryResult(m.ID)
				return nil
			}
			if retry := c.retries[m.ID]; retry != nil && retry.timer != nil {
				retry.timer.Stop()
			}
			delete(c.retries, m.ID)
			delete(c.s.Notices, m.ID)
			return c.persist()
		}
		if m.Error != "" {
			for _, j := range c.active {
				if j.waiting.ID == m.ID {
					c.interrupt(j, "failed", "交互请求发送失败，操作未获许可。")
				}
			}
		}
		return nil
	}
	if c.stopped || (m.Kind != "input" && m.Kind != "access") {
		return errors.New("service is not accepting tasks")
	}
	if m.Kind == "access" {
		return c.enqueue(m, wait)
	}
	if at, ok := c.s.Seen[m.ID]; ok && time.Since(at) <= 24*time.Hour {
		return c.confirmAccess(m)
	}
	for _, a := range c.admissions {
		if a.message.Kind == "input" && a.message.ID == m.ID {
			return c.waitAdmission(a, wait)
		}
	}
	switch m.Op {
	case "allow", "deny", "answer", "cancel":
		c.s.invalidateProject(m)
		c.s.reserve(m, time.Now())
		if err := c.persist(); err != nil {
			return err
		}
		c.send(Message{Kind: "ack", ID: m.ID})
		c.action(m)
		return c.err
	}
	/* A linked task cannot change targets. The normal authorization and
	   pause checks can reject it before unrelated checkouts finish. */
	if m.Op == "task" && m.Session != "" {
		if r := c.s.Sessions[m.Session]; r != nil && r.Control != "remote" {
			c.route(m, nil)
			return c.err
		}
	}
	return c.enqueue(m, wait)
}

/*
confirmAccess applies current grants on private refusals and duplicate
deliveries without reserving an ID or repeating the original operation.
*/
func (c *Coordinator) confirmAccess(m Message) error {
	if c.s.invalidateProject(m) && c.persist() != nil {
		return c.err
	}
	c.ackRoute(m)
	return nil
}

// ackRoute returns only the previously committed association, never a prompt,
// a new selection or authority to use the session.
func (c *Coordinator) ackRoute(m Message) {
	ack := Message{Kind: "ack", ID: m.ID}
	if m.Kind == "resolve" || m.State == "track" {
		ack.State, ack.Chat = "resolved", m.Chat
		if r := c.s.Sessions[c.s.Routes[key(m.Chat, m.ID)]]; r != nil && r.Chat == m.Chat {
			ack.Session, ack.Project = r.ID, r.Project
		}
	}
	c.send(ack)
}

/* enqueue preserves the order of private access updates and project selections. */
func (c *Coordinator) enqueue(m Message, wait bool) error {
	if len(c.admissions) >= 256 {
		return errors.New("service admission queue exhausted")
	}
	a := admission{message: m, done: make(chan struct{})}
	/* Earlier selection commands may still change the target. Record which
	   sessions were paused now, then check the resolved target in FIFO order. */
	if m.Op == "task" && m.Session == "" {
		for id, r := range c.s.Sessions {
			if r.Control != "remote" && r.Chat == m.Chat && r.Group == m.Group && (r.Group || r.Owner == m.User) {
				a.paused = append(a.paused, id)
			}
		}
	}
	c.admissions = append(c.admissions, a)
	if len(c.admissions) == 1 {
		c.wg.Go(c.admit)
	}
	return c.waitAdmission(a, wait)
}

/* waitAdmission lets duplicate submissions share the original persistence decision. */
func (c *Coordinator) waitAdmission(a admission, wait bool) error {
	if wait {
		c.mu.Unlock()
		<-a.done
		c.mu.Lock()
	}
	return c.err
}

/* admit serializes routing and joins all outstanding admissions on shutdown. */
func (c *Coordinator) admit() {
	for {
		c.mu.Lock()
		a := c.admissions[0]
		if !c.stopped {
			c.route(a.message, a.paused)
		}
		c.admissions[0] = admission{}
		c.admissions = c.admissions[1:]
		close(a.done)
		empty := len(c.admissions) == 0
		c.mu.Unlock()
		if empty {
			return
		}
	}
}

/* route persists any preference change and the complete admission before acknowledgement. */
func (c *Coordinator) route(m Message, paused []string) {
	if m.Kind == "access" {
		c.confirmAccess(m)
		return
	}
	r := router{store: c.s, ctx: c.intake, workspace: func(run func()) {
		c.mu.Unlock()
		defer c.mu.Lock()
		run()
	}}
	out := r.route(m, paused...)
	if c.stopped {
		return
	}
	if m.Op == "archive" && out.Session != "" && c.s.Sessions[out.Session].Archived {
		c.clearControlNotices(out.Session)
	}
	c.s.reserve(m, time.Now())
	if m.State == "track" {
		if c.s.Routes == nil {
			c.s.Routes = make(map[string]string)
		}
		k := key(m.Chat, m.ID)
		if out.Session == "" {
			delete(c.s.Routes, k)
		} else {
			c.s.Routes[k] = out.Session
		}
	}
	if c.persist() != nil {
		return
	}
	c.ackRoute(m)
	c.send(out)
	if out.Task != "" {
		ctx, cancel := context.WithCancel(context.Background())
		j := &job{ctx: ctx, cancel: cancel, session: *c.s.Sessions[out.Session], base: out, prompt: m.Text, remaining: c.runTime}
		c.queue = append(c.queue, j)
		c.arm(j, c.queueTime, "排队超时，未执行。")
		c.schedule()
	}
}

/* action consumes a pending request only for its initiating user and task. */
func (c *Coordinator) action(m Message) {
	b, ok := c.s.Pending[m.Task]
	if !ok || b.User != m.User || b.Chat != m.Chat || !slices.Contains(m.Allowed, b.Project) || m.Group != b.Group || m.Group && m.Project != b.Project || m.Session != "" && m.Session != b.Session {
		c.send(notice(m, "仅任务发起人可操作有效的请求。"))
		return
	}
	j := c.active[b.Session]
	if m.Op == "cancel" {
		if j != nil && j.base.Task == m.Task {
			c.interrupt(j, "cancelled", "已取消，已产生的改动保留。")
			return
		}
		for _, q := range c.queue {
			if q.base.Task == m.Task {
				c.remove(q, "cancelled", "已移出队列。")
				return
			}
		}
	}
	if j == nil || j.ctx.Err() != nil || j.base.Task != m.Task || m.Request == "" || m.Request != j.waiting.Request ||
		!(j.waiting.Kind == "approval" && (m.Op == "allow" || m.Op == "deny") || j.waiting.Kind == "question" && m.Op == "answer" && m.Text != "") {
		c.send(notice(m, "请求已失效。"))
		return
	}
	if c.expire(j) {
		return
	}
	if m.ExpiresAt != 0 && time.Now().UnixMilli() >= m.ExpiresAt {
		c.interrupt(j, "failed", "交互确认已超时，操作未获许可。")
		return
	}
	j.waiting = Message{}
	j.deadline = time.Time{}
	j.stopClock()
	text := map[string]string{"allow": "已批准本次操作。", "deny": "已拒绝本次操作。", "answer": "已回复。"}[m.Op]
	c.send(j.event("notice", "", text))
	j.response <- m
}

/* expire rechecks the deadline under the admission lock even if the timer is still waiting for it. */
func (c *Coordinator) expire(j *job) bool {
	if j.deadline.IsZero() || time.Now().Before(j.deadline) {
		return false
	}
	if c.active[j.session.ID] == j {
		c.interrupt(j, "timeout", j.deadlineReason)
	} else {
		c.remove(j, "timeout", j.deadlineReason)
	}
	return true
}

/* stopClock prevents a stale timer from cancelling a later phase. */
func (j *job) stopClock() {
	j.clockMu.Lock()
	defer j.clockMu.Unlock()
	j.generation++
	if j.clock != nil {
		j.clock.Stop()
	}
}

/* arm invalidates callbacks from previous deadlines before switching clocks. */
func (c *Coordinator) arm(j *job, d time.Duration, reason string) {
	j.stopClock()
	epoch := j.generation
	j.deadline = time.Now().Add(d)
	j.deadlineReason = reason
	j.clock = time.AfterFunc(d, func() {
		/* Interrupt tools on time even when a durable update holds the admission lock.
		   Never take the admission lock while holding the clock lock. */
		j.clockMu.Lock()
		current := epoch == j.generation
		if current {
			j.cancel()
		}
		j.clockMu.Unlock()
		if current {
			c.mu.Lock()
			defer c.mu.Unlock()
			if epoch == j.generation {
				c.expire(j)
			}
		}
	})
}

/* remove settles a queued admission without invoking its runner. */
func (c *Coordinator) remove(j *job, state, text string) {
	if i := slices.Index(c.queue, j); i >= 0 {
		c.queue = slices.Delete(c.queue, i, i+1)
		c.finish(j, state, text)
	}
}

/* interrupt retains the session slot until the runner confirms termination. */
func (c *Coordinator) interrupt(j *job, state, text string) {
	if j.stopState != "" {
		return
	}
	if state == "timeout" && j.lastTool != "" {
		text += " 最近调用：" + j.lastTool + "。操作效果未确认，请检查工作目录。"
	}
	j.stopState, j.reason = state, text
	j.cancel()
	if j.terminal == nil {
		c.send(j.event("progress", "waiting", "仍在确认任务是否停止，当前会话已暂停。"))
	}
}

func (j *job) event(kind, state, text string) Message {
	m := j.base
	m.ID = newID()
	m.Kind = kind
	m.State = state
	m.Text = text
	return m
}

/* finish persists a notification before sending it to the adapter. */
func (c *Coordinator) finish(j *job, state, text string) {
	j.cancel()
	j.stopClock()
	if j.terminal != nil {
		j.terminal.done <- j.event("result", state, text)
		return
	}
	delete(c.s.Pending, j.base.Task)
	result := j.event("result", state, text)
	c.s.Notices[result.ID] = result
	if c.persist() == nil {
		c.send(j.event("progress", state, state))
		c.send(result)
	}
}

/* schedule skips busy sessions without reordering tasks within a session. */
func (c *Coordinator) schedule() {
	for !c.stopped && len(c.active) < c.limit {
		i := slices.IndexFunc(c.queue, func(j *job) bool { return c.active[j.session.ID] == nil })
		if i < 0 {
			return
		}
		j := c.queue[i]
		if c.expire(j) {
			continue
		}
		c.queue = slices.Delete(c.queue, i, i+1)
		c.active[j.session.ID] = j
		if j.terminal == nil {
			c.send(j.event("progress", "running", "执行中"))
		}
		c.startClock(j)
		c.wg.Add(1)
		go c.execute(j)
	}
}

/* startClock resumes the remaining cumulative execution budget. */
func (c *Coordinator) startClock(j *job) {
	j.began = time.Now()
	c.arm(j, j.remaining, "执行超时，保留已有改动，请检查后继续。")
}

/* execute holds exclusive run ownership until cleanup and result publication. */
func (c *Coordinator) execute(j *job) {
	defer c.wg.Done()
	var text string
	var err error
	defer func() {
		failure := recover()
		c.mu.Lock()
		defer c.mu.Unlock()
		c.expire(j)
		state := "completed"
		switch {
		case j.stopState != "":
			state, text = j.stopState, j.reason
		case j.ctx.Err() != nil:
			state, text = "cancelled", "本地任务已取消。"
		case failure != nil || err != nil:
			state = "failed"
			if text == "" {
				text = "任务失败，请在本地检查配置或运行记录。"
			}
		case text == "":
			text = "已完成。"
		}
		if j.uncertainMCP {
			text += "\n" + mcpWarning
		}
		delete(c.active, j.session.ID)
		c.finish(j, state, text)
		c.schedule()
	}()
	if !c.s.valid(j.ctx, &j.session) {
		err = errors.New("workspace unavailable")
		return
	}
	c.mu.Lock()
	expired := c.expire(j)
	c.mu.Unlock()
	if expired || j.ctx.Err() != nil {
		return
	}
	text, err = c.run(j.ctx, j.session, j.prompt, func(ctx context.Context, m Message) (Message, error) { return c.interact(ctx, j, m) })
}

/* interact serializes concurrent tool questions and pauses execution time during a human wait. */
func (c *Coordinator) interact(ctx context.Context, j *job, m Message) (Message, error) {
	// A cancelled call can still report its outcome after ctx.Done.
	// This internal notice never waits for a controller or grants permission.
	if m.Kind == "mcp_uncertain" {
		c.mu.Lock()
		defer c.mu.Unlock()
		j.uncertainMCP = true
		if j.terminal == nil {
			/*
			   The next model turn or a human decision may outlive this process.

			   Keep the warning on this task until its durable result replaces it.
			*/
			pending, ok := c.s.Pending[j.base.Task]
			if !ok || pending.State == pendingMCPUncertain {
				return Message{}, nil
			}
			pending.State = pendingMCPUncertain
			c.s.Pending[j.base.Task] = pending
			return Message{}, c.persist()
		}
		if r := c.s.Sessions[j.session.ID]; !r.LocalMCPUncertain {
			/* A disconnected terminal may never receive the result. Retain
			   only the warning flag, outside the channel delivery queue. */
			r.LocalMCPUncertain = true
			return Message{}, c.persist()
		}
		return Message{}, nil
	}
	if m.Kind == "progress" && j.terminal != nil {
		return j.terminal.respond(ctx, m)
	}
	if m.Kind == "progress" {
		c.mu.Lock()
		defer c.mu.Unlock()
		if j.ctx.Err() == nil {
			j.lastTool = m.Text
			if j.waiting.ID == "" {
				c.send(j.event("progress", "running", m.Text))
			}
		}
		return Message{}, j.ctx.Err()
	}
	j.prompts.Lock()
	defer j.prompts.Unlock()
	c.mu.Lock()
	if j.ctx.Err() != nil || c.active[j.session.ID] != j {
		c.mu.Unlock()
		return Message{}, context.Canceled
	}
	j.remaining -= time.Since(j.began)
	if j.remaining <= 0 {
		c.interrupt(j, "timeout", "执行超时，保留已有改动。")
		c.mu.Unlock()
		return Message{}, context.DeadlineExceeded
	}
	if j.terminal != nil {
		c.arm(j, c.waitTime, "等待超时，操作未获许可。")
		c.mu.Unlock()
		answer, err := j.terminal.respond(ctx, m)
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.expire(j) || j.ctx.Err() != nil {
			return Message{}, context.Canceled
		}
		c.startClock(j)
		return answer, err
	}
	request := j.event(m.Kind, "waiting", m.Text)
	request.Request = newID()
	request.Options = m.Options
	ch := make(chan Message, 1)
	j.response = ch
	j.waiting = request
	c.arm(j, c.waitTime, "等待超时，卡片已失效。")
	c.send(j.event("progress", "waiting", "等待发起人回应"))
	c.send(request)
	c.mu.Unlock()
	var answer Message
	var err error
	select {
	case answer = <-ch:
	case <-ctx.Done():
		err = ctx.Err()
	case <-j.ctx.Done():
		err = j.ctx.Err()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	j.waiting = Message{}
	if j.ctx.Err() != nil {
		return Message{}, j.ctx.Err()
	}
	c.startClock(j)
	c.send(j.event("progress", "running", "执行中"))
	return answer, err
}

func (c *Coordinator) halt() {
	if c.stopped {
		return
	}
	c.stopped = true
	c.stopIntake()
	for _, retry := range c.retries {
		if retry.timer != nil {
			retry.timer.Stop()
		}
	}
	for _, j := range c.active {
		c.interrupt(j, "interrupted", "服务停止，任务中断，请检查后继续。")
	}
	for _, cancel := range c.local {
		cancel()
	}
	for len(c.queue) > 0 {
		c.remove(c.queue[0], "interrupted", "服务停止，任务未执行。")
	}
	c.signal()
}

/* Stop closes admissions before propagating cancellation to all tasks. */
func (c *Coordinator) Stop() { c.mu.Lock(); defer c.mu.Unlock(); c.halt() }

/* Wait joins accepted operations after Stop. */
func (c *Coordinator) Wait() { c.wg.Wait() }
