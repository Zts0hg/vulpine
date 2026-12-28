package agenthost

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/memory"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/schema"
	"github.com/Zts0hg/vulpine/internal/session"
)

/* serviceFile writes only test-owned model inputs and settings. */
func serviceFile(t *testing.T, root, relative, content string) {
	t.Helper()
	p := filepath.Join(root, relative)
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

/*
TestServiceHandoffRecoversDurableFinish retries only the blocked metadata
write and keeps the same live session after a successful repair.
*/
func TestServiceHandoffRecoversDurableFinish(t *testing.T) {
	ctx := t.Context()
	requests := make(chan modelObservation, 3)
	cfg := embeddedConfig(t, modelEndpoint(t, "handoff", requests).URL)
	cfg.ProjectRoot = t.TempDir()
	created, err := NewService(ctx, cfg, ServiceOptions{StorageDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	h := created.(*host)
	defer h.Close(ctx)
	store := &finishFaultStore{FileStore: h.composition.store}
	store.fail.Store(true)
	h.composition.harness, err = vulpineruntime.NewRuntimeHarness(store, h.composition.dependencies())
	if err != nil {
		t.Fatal(err)
	}
	s, err := OpenServiceSession(ctx, h)
	if err != nil {
		t.Fatal(err)
	}
	result, err := s.Run(ctx, agent.RunRequest{Prompt: "before handoff"}, nil)
	if err != nil || result.Status != agent.StatusSucceeded || store.attempts.Load() != 1 {
		t.Fatalf("unexpected run %+v err=%v", result, err)
	}
	if err := CheckServiceSession(ctx, s); err == nil || store.attempts.Load() != 2 {
		t.Fatal("admitted a handoff with a failed terminal write")
	}
	store.fail.Store(false)
	if err := CheckServiceSession(ctx, s); err != nil || store.attempts.Load() != 3 || len(requests) != 1 {
		t.Fatalf("unexpected recovery %v, writes=%d requests=%d", err, store.attempts.Load(), len(requests))
	}
	if _, err := s.Run(ctx, agent.RunRequest{Prompt: "after handoff"}, nil); err != nil {
		t.Fatal(err)
	}
	<-requests
	if history := (<-requests).history; !slices.Equal(history, []string{"before handoff", "after handoff"}) {
		t.Fatalf("history=%q", history)
	}
}

/* TestServiceSessionResume uses the same host API for local and channel requests. */
func TestServiceSessionResume(t *testing.T) {
	requests := make(chan modelObservation, 8)
	cfg := embeddedConfig(t, modelEndpoint(t, "service", requests).URL)
	cfg.ProjectRoot = t.TempDir()
	cfg.AllowedTools = []string{"skill", "read_file"}
	serviceFile(t, cfg.WorkDir, "AGENTS.md", "worktree instruction")
	serviceFile(t, cfg.ProjectRoot, "AGENTS.md", "wrong directory")
	serviceFile(t, cfg.ProjectRoot, ".vulpine/skills/shared/SKILL.md", "---\ndescription: intended project skill\n---\nOK")
	serviceFile(t, cfg.WorkDir, ".vulpine/skills/untrusted/SKILL.md", "---\ndescription: unauthorized task config\n---\nOK")
	serviceFile(t, cfg.UserHome, ".vulpine/skills/personal/SKILL.md", "---\ndescription: personal skill\n---\nOK")
	serviceFile(t, cfg.UserHome, ".claude/skills/other/SKILL.md", "---\ndescription: ungranted skill\n---\nOK")
	serviceFile(t, cfg.UserHome, ".vulpine/memory/MEMORY.md", "private memory")
	project := cfg
	project.WorkDir = cfg.ProjectRoot
	installSkillFixture(t, project, "package skill fixture")
	opts := ServiceOptions{StorageDir: t.TempDir()}
	var info agent.SessionInfo
	ctx := t.Context()
	for i, prompt := range []string{"remote task $untrusted", "local work", "new remote task"} {
		if i == 1 {
			opts.PersonalSkills = []string{"personal"}
		}
		h, err := NewService(ctx, cfg, opts)
		if err != nil {
			t.Fatal(err)
		}
		if len(h.Catalog().Entries) != 1 {
			t.Fatalf("missing authorized package: %+v", h.Catalog())
		}
		var s agent.Session
		if i == 0 {
			s, err = h.CreateSession(ctx, agent.SessionOptions{})
		} else {
			s, err = h.OpenSession(ctx, info.ID, agent.SessionOptions{})
		}
		if err != nil {
			t.Fatal(err)
		}
		info = s.Info()
		if info.WorkDir != cfg.WorkDir || !strings.HasPrefix(info.Directory, opts.StorageDir+string(os.PathSeparator)) {
			t.Fatalf("wrong workspace or storage: %+v", info)
		}
		if i == 0 {
			if _, err := session.NewFileStoreWithHome(cfg.WorkDir, cfg.UserHome).Open(session.ID(info.ID)); !errors.Is(err, session.ErrNotFound) {
				t.Fatalf("ordinary resume opened service state: %v", err)
			}
			path := memory.NewSessionStore(cfg.WorkDir, info.Directory).WorkingMemoryPath()
			if err := os.WriteFile(path, []byte("remember-this-feature"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		turns := 0
		result, err := s.Run(ctx, agent.RunRequest{Prompt: prompt, Options: agent.RunOptions{MaxTurns: &turns}}, nil)
		if err != nil || result.FinalMessage != "complete" {
			t.Fatalf("run: %+v, %v", result, err)
		}
		req := <-requests
		if len(req.history) != i+1 || req.history[i] != prompt || req.model != "test-model" {
			t.Fatalf("history=%v model=%s", req.history, req.model)
		}
		for _, text := range []string{"worktree instruction", "intended project skill", "remember-this-feature"} {
			if !strings.Contains(req.system, text) {
				t.Fatalf("missing %q in %q", text, req.system)
			}
		}
		for _, text := range []string{"wrong directory", "private memory", "ungranted skill", "unauthorized task config"} {
			if strings.Contains(req.system, text) {
				t.Fatalf("unexpected %q in service prompt", text)
			}
		}
		if strings.Contains(req.system, "personal skill") != (i > 0) {
			t.Fatalf("personal skill grant ignored at %d", i)
		}
		if err := h.Close(ctx); err != nil {
			t.Fatal(err)
		}
	}
	lines, err := ServiceHistory(info)
	if err != nil || !slices.ContainsFunc(lines, func(line string) bool { return strings.Contains(line, "local work") }) {
		t.Fatalf("history=%q err=%v", lines, err)
	}
}

/*
TestServiceHandoffSplitToolPreview checks live handoff and local history
when the 2048-byte preview ends partway through a Chinese character.
*/
func TestServiceHandoffSplitToolPreview(t *testing.T) {
	ctx := t.Context()
	steps := []serviceStep{{"read_file", `{"path":"large.txt"}`}}
	cfg := embeddedConfig(t, serviceToolsEndpoint(t, steps, make(chan string, 1)))
	cfg.ProjectRoot = t.TempDir()
	cfg.AllowedTools = []string{"read_file"}
	serviceFile(t, cfg.WorkDir, "large.txt", strings.Repeat("中", 20_000))
	h, err := NewService(ctx, cfg, ServiceOptions{StorageDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(ctx)
	s, err := OpenServiceSession(ctx, h)
	if err != nil {
		t.Fatal(err)
	}
	result, err := s.Run(ctx, agent.RunRequest{Prompt: "read large.txt"}, nil)
	if err != nil || result.FinalMessage != "done" {
		t.Fatalf("run: %+v, %v", result, err)
	}
	log := &session.StoredSession{RootDir: s.Info().Directory, Source: session.SOURCEService}
	records, err := session.NewMessageLog(log).LoadRecords()
	if err != nil || !slices.ContainsFunc(records, func(r session.MessageRecord) bool {
		return r.Message.ToolCallID != "" && strings.Contains(r.Message.Content, "中\ufffd\ufffd")
	}) {
		t.Fatalf("missing split character in saved tool preview, err=%v", err)
	}
	if err := CheckServiceSession(ctx, s); err != nil {
		t.Fatalf("handoff after read: %v", err)
	}
	lines, err := ServiceHistory(s.Info())
	if err != nil || !slices.Equal(lines, []string{"user: read large.txt", "assistant: done"}) {
		t.Fatalf("history=%q err=%v", lines, err)
	}
	data, err := os.ReadFile(log.MessagesPath())
	if err != nil {
		t.Fatal(err)
	}
	serviceFile(t, log.RootDir, "messages.jsonl", strings.Replace(string(data), "中", "文", 1))
	if err := CheckServiceSession(ctx, s); !errors.Is(err, vulpineruntime.ErrSessionRecoveryRequired) {
		t.Fatalf("handoff after changing the saved preview: %v", err)
	}
}

// TestServiceHistoryMixedResults excludes ID-less tool output but keeps the next run's prompt.
func TestServiceHistoryMixedResults(t *testing.T) {
	dir := t.TempDir()
	log := session.NewMessageLog(&session.StoredSession{RootDir: dir, Source: session.SOURCEService})
	for _, m := range []schema.Message{
		{Role: schema.RoleUser, Content: "start"},
		{Role: schema.RoleAssistant, Content: "checking", ToolCalls: []schema.ToolCall{{Name: "read_file"}, {ID: "q", Name: "ask_user_question"}, {Name: "read_file"}}},
		{Role: schema.RoleUser, Content: "file output"},
		{Role: schema.RoleUser, ToolCallID: "q", Content: "internal result"},
	} {
		if _, err := log.Append("one", m); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := log.Append("two", schema.Message{Role: schema.RoleUser, Content: "continue"}); err != nil {
		t.Fatal(err)
	}
	lines, err := ServiceHistory(agent.SessionInfo{ID: "sid", Directory: dir})
	if err != nil || !slices.Equal(lines, []string{"user: start", "assistant: checking", "user: continue"}) {
		t.Fatalf("lines=%q err=%v", lines, err)
	}
}

/* TestServiceHistoryLargeHandoff checks recovery and local display after JSON escaping expands a record. */
func TestServiceHistoryLargeHandoff(t *testing.T) {
	ctx := t.Context()
	cfg := embeddedConfig(t, "http://127.0.0.1:1")
	cfg.ProjectRoot = t.TempDir()
	opts := ServiceOptions{StorageDir: t.TempDir()}
	store := session.NewServiceStore(cfg.WorkDir, opts.StorageDir)
	saved, err := store.Create(session.CreateOptions{Source: session.SOURCEService})
	if err != nil {
		t.Fatal(err)
	}
	msg := schema.Message{Role: schema.RoleAssistant, Content: strings.Repeat("&", 2<<20)}
	if _, err := store.AppendMessage(saved, "remote", msg, ""); err != nil {
		t.Fatal(err)
	}
	h, err := NewService(ctx, cfg, opts)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(ctx)
	s, err := OpenServiceSession(ctx, h)
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckServiceSession(ctx, s); err != nil {
		t.Errorf("handoff failed: %v", err)
	}
	lines, err := ServiceHistory(s.Info())
	if err != nil || len(lines) != 1 || lines[0] != "assistant: "+msg.Content {
		t.Fatalf("local display returned %d lines, err = %v", len(lines), err)
	}
}

/* TestOpenServiceSessionUsesOneDurableIdentity refuses ambiguous or damaged history. */
func TestOpenServiceSessionUsesOneDurableIdentity(t *testing.T) {
	ctx := t.Context()
	cfg := embeddedConfig(t, "http://127.0.0.1:1")
	cfg.ProjectRoot = t.TempDir()
	opts := ServiceOptions{StorageDir: t.TempDir()}
	h, err := NewService(ctx, cfg, opts)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(ctx)
	s, err := OpenServiceSession(ctx, h)
	if err != nil {
		t.Fatal(err)
	}
	info := s.Info()
	if _, err := OpenServiceSession(ctx, h); err == nil {
		t.Fatal("second writer admitted")
	}
	if err := s.Close(ctx); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenServiceSession(ctx, h)
	if err != nil || reopened.Info() != info {
		t.Fatalf("failed to resume %+v: %v", info, err)
	}
	if err := reopened.Close(ctx); err != nil {
		t.Fatal(err)
	}
	serviceFile(t, info.Directory, "session.json", "{")
	if _, err := OpenServiceSession(ctx, h); err == nil {
		t.Fatal("silently started a fresh session over damaged history")
	}
}

/* TestServiceRejectsMissingStorage prevents a fallback to an ordinary local session. */
func TestServiceRejectsMissingStorage(t *testing.T) {
	cfg := embeddedConfig(t, "http://127.0.0.1:1")
	cfg.ProjectRoot = t.TempDir()
	for _, dir := range []string{"", "relative", cfg.UserHome, cfg.WorkDir} {
		if h, err := NewService(context.Background(), cfg, ServiceOptions{StorageDir: dir}); err == nil || h != nil {
			t.Fatalf("accepted invalid storage %q", dir)
		}
	}
}
