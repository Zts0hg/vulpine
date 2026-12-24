package mcpintegration

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Zts0hg/vulpine/internal/mcpconfig"
	"github.com/Zts0hg/vulpine/internal/permission"
	"github.com/Zts0hg/vulpine/internal/schema"
	"github.com/Zts0hg/vulpine/internal/toolpolicy"
	"github.com/Zts0hg/vulpine/internal/toolprotocol"
	"github.com/Zts0hg/vulpine/internal/tools"
)

/* TestServiceMCPGatesLaunchAndReconnect checks actual connector calls across scope changes. */
func TestServiceMCPGatesLaunchAndReconnect(t *testing.T) {
	home, project, work := t.TempDir(), t.TempDir(), t.TempDir()
	hostConfig(t, home, "user")
	hostConfig(t, work, "task")
	cfg := filepath.Join(project, ".vulpine", "mcp.json")
	if err := os.MkdirAll(filepath.Dir(cfg), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, []byte(`{"mcpServers":{"browser":{"transport":"stdio","command":"approved"}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	var calls []string
	connect := func(_ context.Context, s mcpconfig.Server) (Client, error) {
		calls = append(calls, s.Definition.Command)
		if s.ScopeDir != work {
			t.Fatalf("MCP process uses wrong cwd: %v", s)
		}
		return &fakeClient{}, nil
	}
	ctx := t.Context()
	grants := []string{"bad"}
	h, err := NewService(ctx, home, project, work, grants, connect)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(ctx)
	if !slices.Equal(calls, []string{"bad", "approved"}) {
		t.Fatalf("connections=%v", calls)
	}
	grants[0] = "browser"
	if err := os.Remove(cfg); err != nil {
		t.Fatal(err)
	}
	_ = h.Reconnect(ctx, "browser")
	if len(calls) != 2 {
		t.Fatalf("reconnect changed access: %v", calls)
	}
	calls = nil
	second, err := NewService(ctx, home, project, work, nil, connect)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close(ctx)
	_ = second.Reconnect(ctx, "bad")
	if len(calls) != 0 {
		t.Fatalf("unapproved launch: %v", calls)
	}
}

/* resourceApprover records prompts and can change the connection during an approval. */
type resourceApprover struct {
	prompts  int
	onPrompt func()
}

/* Approve grants only this operation so later reads require their own assessment. */
func (a *resourceApprover) Approve(context.Context, permission.ApprovalRequest) (permission.UserDecision, error) {
	a.prompts++
	if a.onPrompt != nil {
		a.onPrompt()
	}
	return permission.UserDecision{Kind: permission.UserAllowOnce}, nil
}

/* TestServiceMCPResourceEligibilityBeforeApproval exercises the permission decorator and execution checks together. */
func TestServiceMCPResourceEligibilityBeforeApproval(t *testing.T) {
	ctx := t.Context()
	home, project := t.TempDir(), t.TempDir()
	hostConfig(t, project, "fixture")
	connect := func(context.Context, mcpconfig.Server) (Client, error) {
		return &fakeClient{result: toolprotocol.ExecutionResult{ContentParts: []schema.ContentPart{{Type: "resource_link", URI: "test://page"}}}}, nil
	}
	h, err := NewService(ctx, home, project, project, nil, connect)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(ctx)
	a := &resourceApprover{}
	coordinator := permission.NewCoordinator(permission.Config{Approver: a})
	mount := func(h *Host) tools.Registry {
		t.Helper()
		r := tools.NewRegistry()
		if err := Mount(r, h.Borrow()); err != nil {
			t.Fatal(err)
		}
		return r
	}
	base := mount(h)
	registry := permission.DecorateRegistry(base, coordinator)
	origin, reader := ToolName("browser", "click"), ResourceToolName("browser")
	call := schema.ToolCall{Name: reader, Arguments: json.RawMessage(`{"uri":"test://page"}`)}
	denied := func(label string, r tools.Registry, ctx context.Context, call schema.ToolCall) {
		t.Helper()
		before := a.prompts
		got := r.Execute(ctx, call)
		if !got.IsError || a.prompts != before || !strings.Contains(got.Output, "tool capability denied") || strings.Contains(got.Output, "test://page") {
			t.Errorf("%s: prompts=%d, result=%+v", label, a.prompts-before, got)
		}
	}
	denied("unknown link", registry, ctx, call)
	denied("invalid request", registry, ctx, schema.ToolCall{Name: reader, Arguments: json.RawMessage(`{"uri":1}`)})
	if got := base.Execute(ctx, schema.ToolCall{Name: origin}); got.IsError {
		t.Fatal(got.Output)
	}
	denied("other server", registry, ctx, schema.ToolCall{Name: ResourceToolName("bad"), Arguments: call.Arguments})
	denied("reader only", registry, toolprotocol.WithCapabilities(ctx, []string{reader}), call)
	denied("no reader", registry, toolprotocol.WithCapabilities(ctx, []string{origin}), call)
	denied("empty snapshot", registry, toolprotocol.WithCapabilities(ctx, nil), call)
	denied("filtered registry", permission.DecorateRegistry(tools.NewFilteredRegistry(base, []string{reader}), coordinator), ctx, call)
	allowed := toolprotocol.WithCapabilities(ctx, []string{origin, reader})
	t.Run("busy server", func(t *testing.T) {
		gate := h.servers["browser"].gate
		<-gate
		defer func() { gate <- struct{}{} }()
		done := make(chan bool, 1)
		go func() {
			scope := toolpolicy.Context{AllowsTool: tools.CallerToolCheck(allowed)}
			result, found, err := base.(tools.PermissionRegistry).AssessPermission(reader, scope, call.Arguments)
			done <- err == nil && found && result.Behavior == toolpolicy.BehaviorHumanOnly
		}()
		select {
		case ok := <-done:
			if !ok {
				t.Error("busy server changed resource eligibility")
			}
		case <-time.After(2 * time.Second):
			t.Error("assessment blocked on the server queue")
		}
	})
	before := a.prompts
	if got := registry.Execute(allowed, call); got.IsError || got.Output != "resource" || a.prompts != before+1 {
		t.Errorf("eligible read: prompts=%d, result=%+v", a.prompts-before, got)
	}
	a.onPrompt = func() {
		if err := h.Reconnect(ctx, "browser"); err != nil {
			t.Fatal(err)
		}
	}
	before = a.prompts
	if got := registry.Execute(ctx, call); !got.IsError || !strings.Contains(got.Output, "stale") || a.prompts != before+1 {
		t.Errorf("reconnected during approval: prompts=%d, result=%+v", a.prompts-before, got)
	}
	a.onPrompt = nil
	fresh := mount(h)
	denied("reconnected", permission.DecorateRegistry(fresh, coordinator), allowed, call)
	if got := fresh.Execute(ctx, schema.ToolCall{Name: origin}); got.IsError {
		t.Fatal(got.Output)
	}
	denied("stale adapter", registry, allowed, call)

	ordinary, err := New(ctx, home, project, connect)
	if err != nil {
		t.Fatal(err)
	}
	defer ordinary.Close(ctx)
	before = a.prompts
	if got := permission.DecorateRegistry(mount(ordinary), coordinator).Execute(ctx, call); !got.IsError || a.prompts != before+1 {
		t.Errorf("ordinary host changed: prompts=%d, result=%+v", a.prompts-before, got)
	}
}
