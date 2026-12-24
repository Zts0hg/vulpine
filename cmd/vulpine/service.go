package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"

	"github.com/Zts0hg/vulpine/internal/agenthost"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/packageconfig"
	"github.com/Zts0hg/vulpine/internal/packageloader"
	"github.com/Zts0hg/vulpine/internal/service"
)

/* validServiceName keeps package selection within one service directory. */
func validServiceName(name string) bool { return packageconfig.ValidatePackageName(name) == nil }

/*
uniqueServiceFields checks the same JSON bytes after the typed decoder has
validated the shape. Struct fields match without regard to case. The keys of
the projects map are exact IDs and can differ in case.
*/
func uniqueServiceFields(d *json.Decoder, projectIDs bool) bool {
	if tok, err := d.Token(); err != nil || tok != json.Delim('{') {
		return false
	}
	seen := make(map[string]bool)
	for d.More() {
		tok, err := d.Token()
		name, ok := tok.(string)
		if err != nil || !ok || seen[name] {
			return false
		}
		if !projectIDs {
			for field := range seen {
				if strings.EqualFold(field, name) {
					return false
				}
			}
		}
		seen[name] = true
		switch {
		case projectIDs:
			if !uniqueServiceFields(d, false) {
				return false
			}
		case strings.EqualFold(name, "projects"):
			if !uniqueServiceFields(d, true) {
				return false
			}
		default:
			if d.Decode(new(json.RawMessage)) != nil {
				return false
			}
		}
	}
	tok, err := d.Token()
	return err == nil && tok == json.Delim('}')
}

/* readServiceConfig validates project and scheduler settings before child startup. */
func readServiceConfig(dir string) (service.Config, error) {
	var cfg service.Config
	f, err := os.Open(filepath.Join(dir, "host.json"))
	if err != nil {
		return cfg, err
	}
	defer f.Close()
	var raw bytes.Buffer
	d := json.NewDecoder(io.TeeReader(f, &raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("host.json: %w", err)
	}
	if d.Decode(new(any)) != io.EOF || len(cfg.Projects) == 0 {
		return cfg, errors.New("host.json requires a projects object")
	}
	if !uniqueServiceFields(json.NewDecoder(&raw), false) {
		return cfg, errors.New("host.json requires unique fields and distinct project IDs")
	}
	if cfg.Concurrency < 0 || cfg.MaxTurns < 0 {
		return cfg, errors.New("negative concurrency or maxTurns in host.json")
	}
	for _, n := range []int{cfg.RunSeconds, cfg.WaitSeconds, cfg.QueueSeconds} {
		if n < 0 || int64(n) > (1<<63-1)/int64(time.Second) {
			return cfg, errors.New("invalid duration in host.json")
		}
	}
	for id, p := range cfg.Projects {
		// Commands and card responses must round-trip the same project ID.
		if id == "" || strings.ContainsAny(id, "/\\") || strings.IndexFunc(id, unicode.IsSpace) >= 0 {
			return cfg, fmt.Errorf("host.json: project name %q must be nonempty and contain no whitespace or slashes", id)
		}
		root, err := service.CanonicalProjectRoot(p.Root)
		if err != nil || service.ValidateProject(root) != nil {
			return cfg, fmt.Errorf("host.json: project %q requires an absolute Git root with a committed HEAD", id)
		}
		p.Root = root
		cfg.Projects[id] = p
	}
	return cfg, nil
}

/* dispatchService keeps control commands separate from ordinary interactive startup. */
func dispatchService(args []string) error {
	home, e := os.UserHomeDir()
	if e != nil {
		return e
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if len(args) == 1 && args[0] == "sessions" || len(args) == 2 && args[0] == "takeover" {
		return runServiceClient(ctx, home, args)
	}
	if len(args) != 2 || args[0] != "start" || !validServiceName(args[1]) {
		return errors.New("usage: vulpine service start <package> | sessions | takeover <id>")
	}
	return launchService(ctx, home, args[1])
}

/* launchService retains the service lock and selected package until shutdown. */
func launchService(ctx context.Context, home, name string) (err error) {
	dir := filepath.Join(home, ".vulpine", "services", name)
	unlock, e := acquireServiceLock(dir)
	if e != nil {
		return e
	}
	defer unlock()
	wd, e := os.Getwd()
	if e != nil {
		return e
	}
	root, e := packageconfig.ResolveProjectRoot(wd, "")
	if e != nil {
		return e
	}
	stores, e := packageconfig.OpenStores(home, root)
	if e != nil {
		return e
	}
	defer stores.Close()
	var cfg service.Config
	var model serviceModel
	child, e := packageloader.StartServiceWithPreflight(ctx, stores, name, func() error {
		/* The foreground service owns its process environment. Task subprocesses
		   must never inherit repository selection from the caller's Git hook. */
		for _, pair := range os.Environ() {
			key, _, _ := strings.Cut(pair, "=")
			if strings.HasPrefix(strings.ToUpper(key), "GIT_") {
				if err := os.Unsetenv(key); err != nil {
					return err
				}
			}
		}
		var err error
		cfg, err = readServiceConfig(dir)
		if err != nil {
			return err
		}
		resolved, err := resolveLLMConfig(home, llmconfig.CLIOverrides{}, os.LookupEnv)
		if err != nil {
			return err
		}
		model, err = prepareServiceModel(home, resolved)
		return err
	})
	if e != nil {
		return e
	}
	defer func() { err = errors.Join(err, child.Close()) }()
	return serveChannel(ctx, home, name, dir, child, cfg, model)
}

/* suppliedVersion validates every explicit version, including null and duplicate fields. */
type suppliedVersion int

func (v *suppliedVersion) UnmarshalJSON(raw []byte) error {
	if string(raw) != "1" || *v != 0 {
		return errors.New("invalid service frame or unsupported version")
	}
	*v = 1
	return nil
}

/* decodeServiceFrame accepts exactly one known JSON frame. */
func decodeServiceFrame(data []byte, m *service.Message) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	var frame struct {
		service.Message
		Version suppliedVersion `json:"version"`
	}
	if d.Decode(&frame) != nil || d.Decode(new(any)) != io.EOF {
		return errors.New("invalid service frame or unsupported version")
	}
	*m = frame.Message
	m.Version = int(frame.Version)
	return m.Validate()
}

/* servicePipes keeps the admission lock independent of adapter I/O. */
type servicePipes struct {
	in     chan service.Message
	out    chan service.Message
	failed chan error
}

/* serviceTransport owns the two pipes independently so incoming actions can unblock a run. */
func serviceTransport(ctx context.Context, child *packageloader.Service) *servicePipes {
	p := &servicePipes{make(chan service.Message), make(chan service.Message, 256), make(chan error, 1)}
	connected, disconnect := context.WithCancelCause(ctx)
	var terminal sync.Once
	fail := func(err error) {
		terminal.Do(func() { p.failed <- err })
	}
	/* Exit and broken stdin stop admission immediately. Give the scanner a bounded
	   chance to report the adapter's own error even if a descendant holds stdout. */
	context.AfterFunc(connected, func() {
		select {
		case <-ctx.Done():
		case <-time.After(250 * time.Millisecond):
			fail(context.Cause(connected))
		}
	})
	go func() {
		disconnect(errors.Join(errors.New("service connection closed"), child.Wait(ctx)))
	}()
	go func() {
		s := bufio.NewScanner(child.Stdout)
		s.Buffer(nil, 8<<20)
		for s.Scan() {
			var m service.Message
			if e := decodeServiceFrame(s.Bytes(), &m); e != nil {
				fail(e)
				return
			}
			if m.Kind == "error" {
				fail(errors.New(terminalField(m.Error)))
				return
			}
			if connected.Err() != nil {
				continue
			}
			select {
			case <-connected.Done():
			case p.in <- m:
			}
		}
		if err := context.Cause(connected); err != nil {
			fail(err)
			return
		}
		fail(errors.Join(errors.New("service connection closed"), s.Err()))
	}()
	go func() {
		enc := json.NewEncoder(child.Stdin)
		enc.SetEscapeHTML(false)
		for {
			select {
			case <-connected.Done():
				return
			case m := <-p.out:
				if e := enc.Encode(m); e != nil {
					disconnect(e)
					return
				}
			}
		}
	}()
	return p
}

/* serveChannel opens application-specific state after a versioned handshake. */
func serveChannel(parent context.Context, home, name, dir string, child *packageloader.Service, cfg service.Config, model serviceModel) (err error) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	p := serviceTransport(ctx, child)
	send := func(m service.Message) {
		select {
		case <-ctx.Done():
		case p.out <- m:
		default:
			cancel()
		}
	}
	send(service.Message{Kind: "init", Package: name, Version: 1, Config: filepath.Join(dir, "channel.json"), Projects: slices.Sorted(maps.Keys(cfg.Projects))})
	var ready service.Message
	select {
	case ready = <-p.in:
		if ready.Kind != "ready" {
			return errors.New("missing service handshake")
		}
	case e := <-p.failed:
		return e
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(30 * time.Second):
		return errors.New("service handshake timed out")
	}
	scope := filepath.Join(dir, fmt.Sprintf("app-%x", sha256.Sum256([]byte(ready.App))))
	cfg.InitializeSession = agenthost.PrepareServiceSession
	run, check, closeHost := newServiceRunner(home, scope, cfg, model)
	defer func() { err = errors.Join(err, closeHost()) }()
	coordinator, e := service.Open(scope, cfg, run, send, check)
	if e != nil {
		return e
	}
	stop, e := startServiceControl(ctx, dir, coordinator)
	if e != nil {
		return e
	}
	defer func() {
		cancel()
		coordinator.Stop()
		stop()
		coordinator.Wait()
	}()
	fmt.Fprintf(os.Stderr, "%s 已连接，已加载 %d 个项目。\n", name, len(cfg.Projects))
	for {
		select {
		case <-ctx.Done():
			if parent.Err() != nil {
				return nil
			}
			return errors.New("service output queue exhausted")
		case e := <-p.failed:
			return e
		case e := <-coordinator.Failed():
			return e
		case m := <-p.in:
			if m.Kind == "receipt" && m.Error != "" {
				fmt.Fprintf(os.Stderr, "service delivery %q failed: %s\n", m.ID, terminalField(m.Error))
			}
			if err := coordinator.Dispatch(m); err != nil {
				return err
			}
		}
	}
}
