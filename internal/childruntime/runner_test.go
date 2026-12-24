package childruntime

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Zts0hg/vulpine/internal/automemory"
	"github.com/Zts0hg/vulpine/internal/permission"
	"github.com/Zts0hg/vulpine/internal/provider"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/schema"
	"github.com/Zts0hg/vulpine/internal/session"
	"github.com/Zts0hg/vulpine/internal/subagent"
	"github.com/Zts0hg/vulpine/internal/tools"
)

type captureProvider struct {
	messages []schema.Message
	tools    []schema.ToolDefinition
}

func (p *captureProvider) Generate(_ context.Context, messages []schema.Message, tools []schema.ToolDefinition) (*provider.GenerateResponse, error) {
	p.messages = append([]schema.Message(nil), messages...)
	p.tools = append([]schema.ToolDefinition(nil), tools...)
	return &provider.GenerateResponse{Message: &schema.Message{Role: schema.RoleAssistant, Content: "child report"}}, nil
}

func (*captureProvider) ProviderProtocol() string { return "openai" }
func (*captureProvider) ModelName() string        { return "child-model" }

func TestNewTreatsTypedNilProviderAsAbsent(t *testing.T) {
	var model *provider.OpenAIProvider
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("New() panicked for typed-nil provider metadata: %v", recovered)
		}
	}()
	runner := New(Config{Provider: model})
	if runner == nil {
		t.Fatal("New() = nil, want runner with absent provider metadata")
	}
	if runner.config.ProviderProtocol != "" || runner.config.Model != "" {
		t.Fatalf("typed-nil provider metadata = protocol %q/model %q, want absent metadata", runner.config.ProviderProtocol, runner.config.Model)
	}
}

func TestRunnerExecutesThroughRuntimeChildProfile(t *testing.T) {
	homeDir := t.TempDir()
	workDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	model := &captureProvider{}
	coordinator := permission.NewCoordinator(permission.Config{
		State: permission.NewState(permission.ModeFullAccess, true),
	})
	runner := New(Config{
		Provider: model, WorkDir: workDir, ParentProfile: TUIInteractive,
		Permission: coordinator,
	})
	result, err := runner.Run(context.Background(), subagent.Request{
		ParentSessionID: "parent-session", ParentRunID: "parent-run", DelegationID: "tool-call",
		Task: "inspect", ReadOnly: true, Depth: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != subagent.OutcomeSucceeded || result.Report != "child report" || result.SessionID == "" || result.RunID == "" {
		t.Fatalf("child outcome = %#v", result)
	}
	if len(model.tools) != 2 || model.tools[0].Name != "bash" || model.tools[1].Name != "read_file" {
		t.Fatalf("child tools = %#v", model.tools)
	}
	child, err := session.NewFileStore(workDir).Open(session.ID(result.SessionID))
	if err != nil {
		t.Fatal(err)
	}
	if child.ParentSessionID != "parent-session" || child.ParentRunID != "parent-run" || child.DelegationID != "tool-call" {
		t.Fatalf("child lineage = %#v", child)
	}
}

type denyingChildApprover struct{ calls int }

/* Approve records any request that reaches human review and denies execution. */
func (a *denyingChildApprover) Approve(context.Context, permission.ApprovalRequest) (permission.UserDecision, error) {
	a.calls++
	return permission.UserDecision{Kind: permission.UserDeny}, nil
}

/* TestChildBashPolicyBeforeApproval exercises both adapters with a closed supervisor and a denying approver. */
func TestChildBashPolicyBeforeApproval(t *testing.T) {
	const service = ParentProfile(vulpineruntime.Service)
	for _, tc := range []struct {
		name               string
		profile            ParentProfile
		fork, readOnly     bool
		command, rejection string
	}{
		{"delegation", service, false, false, "jobs -x setsid printf denied", "Service Bash rejected"},
		{"fork", service, true, false, "compgen -C 'setsid printf denied'", "Service Bash rejected"},
		{"forwarded child", service, false, false, "jobs -x git status", "Supervised Bash rejected"},
		{"nested child", service, true, false, "compgen -W '$(git status)'", "Supervised Bash rejected"},
		{"ordinary forwarding", service, true, false, "jobs -x printf ok", ""},
		{"child restriction", service, true, false, "git status", "Supervised Bash rejected"},
		{"read only", service, false, true, "printf data > out", "Read-only Bash rejected"},
		{"foreground", service, false, false, "printf data > out", ""},
		{"ordinary child", TUIInteractive, true, false, "jobs -x setsid printf denied", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			work := t.TempDir()
			supervisor := tools.NewBashProcessSupervisor()
			if err := supervisor.StopAndWait(); err != nil {
				t.Fatal(err)
			}
			args, err := json.Marshal(map[string]string{"command": tc.command})
			if err != nil {
				t.Fatal(err)
			}
			call := schema.ToolCall{ID: "child-bash", Name: "bash", Arguments: args}
			var output string
			model := childModelFunc(func(_ context.Context, messages []schema.Message, _ []schema.ToolDefinition) (*provider.GenerateResponse, error) {
				for _, message := range messages {
					if message.ToolCallID == call.ID {
						output = message.Content
						return &provider.GenerateResponse{Message: &schema.Message{Role: schema.RoleAssistant, Content: "done"}}, nil
					}
				}
				return &provider.GenerateResponse{Message: &schema.Message{Role: schema.RoleAssistant, ToolCalls: []schema.ToolCall{call}}}, nil
			})
			approver := &denyingChildApprover{}
			config := Config{
				Provider: model, HomeDir: t.TempDir(), WorkDir: work, ParentProfile: tc.profile,
				SupervisorFactory: func() *tools.BashProcessSupervisor { return supervisor },
				Permission:        permission.NewCoordinator(permission.Config{Workspace: work, CWD: work, Approver: approver}),
			}
			if tc.fork {
				fork := NewForkRunner(config, ForkBinding{ParentSessionID: "parent", ParentRunID: "run", ReadOnly: tc.readOnly}, ChildObservation{})
				_, err = fork.Run(t.Context(), "inspect", "", nil)
			} else {
				task := json.RawMessage(`{"task":"inspect","read_only":false}`)
				if tc.readOnly {
					task = json.RawMessage(`{"task":"inspect"}`)
				}
				_, err = subagent.NewTool(New(config), "parent").Execute(t.Context(), task)
			}
			if err != nil {
				t.Fatal(err)
			}
			if tc.rejection == "" {
				if approver.calls != 1 || !strings.Contains(output, "denied by user") {
					t.Errorf("expected ordinary review, prompts=%d output=%q", approver.calls, output)
				}
			} else if approver.calls != 0 || !strings.Contains(output, tc.rejection) {
				t.Errorf("expected %q before review, prompts=%d output=%q", tc.rejection, approver.calls, output)
			}
		})
	}
}

func TestRunnerStoresChildSessionUnderFrozenHomeDir(t *testing.T) {
	ambientHome := t.TempDir()
	configuredHome := t.TempDir()
	workDir := t.TempDir()
	t.Setenv("HOME", ambientHome)
	runner := New(Config{
		Provider: &captureProvider{}, WorkDir: workDir, HomeDir: configuredHome,
		ParentProfile: CLIExec,
	})

	result, err := runner.Run(context.Background(), subagent.Request{
		ParentSessionID: "parent-session", ParentRunID: "parent-run", DelegationID: "tool-call",
		Task: "inspect", ReadOnly: true, Depth: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := session.NewFileStoreWithHome(workDir, configuredHome).Open(session.ID(result.SessionID)); err != nil {
		t.Fatalf("open child session from configured home: %v", err)
	}
	if _, err := session.NewFileStoreWithHome(workDir, ambientHome).Open(session.ID(result.SessionID)); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("open child session from ambient home error = %v, want ErrNotFound", err)
	}
}

func TestCLIExecRunnerExecutesWithoutPermissionCoordinator(t *testing.T) {
	homeDir := t.TempDir()
	workDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	model := &captureProvider{}
	runner := New(Config{
		Provider: model, WorkDir: workDir, ParentProfile: CLIExec,
	})

	result, err := runner.Run(context.Background(), subagent.Request{
		ParentSessionID: "parent-session", ParentRunID: "parent-run", DelegationID: "tool-call",
		Task: "inspect", ReadOnly: true, Depth: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != subagent.OutcomeSucceeded || result.Report != "child report" {
		t.Fatalf("child outcome = %#v", result)
	}
	if len(model.tools) != 2 || model.tools[0].Name != "bash" || model.tools[1].Name != "read_file" {
		t.Fatalf("child tools = %#v", model.tools)
	}
}

func TestRunnerPreservesExplicitEmptyParentTools(t *testing.T) {
	homeDir := t.TempDir()
	workDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	model := &captureProvider{}
	runner := New(Config{
		Provider: model, WorkDir: workDir, ParentProfile: CLIExec,
		ParentTools: []string{},
	})

	result, err := runner.Run(context.Background(), subagent.Request{
		ParentSessionID: "parent-session", ParentRunID: "parent-run", DelegationID: "tool-call",
		Task: "inspect", ReadOnly: false, Depth: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != subagent.OutcomeSucceeded || result.Report != "child report" {
		t.Fatalf("child outcome = %#v", result)
	}
	if len(model.tools) != 0 {
		t.Fatalf("child tools = %#v, want no tools from explicit empty parent ceiling", model.tools)
	}
}

func TestDelegationPolicyAllowsOnlyProfilesWithSatisfiedPermissionSemantics(t *testing.T) {
	for _, test := range []struct {
		profile ParentProfile
		want    bool
	}{
		{profile: CLIExec, want: true},
		{profile: AutodevPipeline, want: true},
		{profile: TUIInteractive, want: false},
	} {
		runner := New(Config{ParentProfile: test.profile})
		if got := runner.DelegationAllowed(); got != test.want {
			t.Fatalf("profile %s DelegationAllowed() = %t, want %t", test.profile, got, test.want)
		}
	}
}

func TestRunnerNormalizesRejectedRequestBeforeAgentResolution(t *testing.T) {
	workDir := t.TempDir()
	runner := New(Config{WorkDir: workDir})

	result, err := runner.Run(context.Background(), subagent.Request{
		ParentSessionID: "parent-session",
		ParentRunID:     "parent-run",
		DelegationID:    "tool-call",
		Agent:           subagent.AgentID("  unknown-agent  "),
		Task:            "inspect",
	})

	if err == nil {
		t.Fatal("unknown agent error = nil")
	}
	if result == nil || result.Status != subagent.OutcomeRejected || result.Depth != 1 {
		t.Fatalf("rejected outcome = %#v, want normalized depth-one rejection", result)
	}
	/* The normalized agent identity enters the outcome, so the reported
	 * rejection names the requested agent without untrimmed whitespace. */
	if result.Agent != subagent.AgentID("unknown-agent") {
		t.Fatalf("rejected agent = %q, want the normalized requested agent", result.Agent)
	}
	if result.ParentSessionID != "parent-session" || result.ParentRunID != "parent-run" || result.DelegationID != "tool-call" {
		t.Fatalf("rejected lineage = %#v", result)
	}
	if _, openErr := session.NewFileStore(workDir).Open(session.ID(result.SessionID)); !errors.Is(openErr, session.ErrNotFound) {
		t.Fatalf("rejected child session lookup error = %v, want ErrNotFound", openErr)
	}
}

/* TestRunnerInheritsParentMemoryPolicy checks that read_file alone cannot
 * expose persistent memory to children of session-only hosts. */
func TestRunnerInheritsParentMemoryPolicy(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	store := automemory.NewStore(home, work)
	for _, entry := range []automemory.Memory{
		{Type: automemory.TypeUser, Name: "user-note", Description: "user-index-marker", Body: "User memory."},
		{Type: automemory.TypeProject, Name: "project-note", Description: "project-index-marker", Body: "Project memory.\n\n**Why:** Test isolation.\n**How to apply:** Check the prompt."},
	} {
		if err := store.Save(entry); err != nil {
			t.Fatal(err)
		}
	}
	for _, test := range []struct {
		profile        ParentProfile
		wantPersistent bool
	}{
		{ParentProfile(vulpineruntime.Embedded), false},
		{CLIExec, true},
		{TUIInteractive, true},
		{AutodevPipeline, true},
	} {
		t.Run(string(test.profile), func(t *testing.T) {
			model := &captureProvider{}
			runner := New(Config{
				Provider: model, HomeDir: home, WorkDir: work, ParentProfile: test.profile,
				ParentTools: []string{"read_file"},
				Permission: permission.NewCoordinator(permission.Config{
					State: permission.NewState(permission.ModeFullAccess, true),
				}),
			})
			result, err := runner.Run(t.Context(), subagent.Request{
				ParentSessionID: "parent-session", ParentRunID: "parent-run", DelegationID: "tool-call",
				Task: "inspect", ReadOnly: true, Depth: 1,
			})
			if err != nil || result == nil || result.Status != subagent.OutcomeSucceeded {
				t.Fatalf("child outcome = %#v, error = %v", result, err)
			}
			if len(model.tools) != 1 || model.tools[0].Name != "read_file" {
				t.Fatalf("child tools = %#v, want read_file", model.tools)
			}
			var prompt strings.Builder
			for _, message := range model.messages {
				prompt.WriteString(message.Content)
			}
			if !strings.Contains(prompt.String(), "Session Working Memory") {
				t.Fatal("child lost session working memory")
			}
			for _, marker := range []string{"user-index-marker", "project-index-marker", "Persistent memory is read-only"} {
				if got := strings.Contains(prompt.String(), marker); got != test.wantPersistent {
					t.Errorf("child prompt contains %q = %t, want %t", marker, got, test.wantPersistent)
				}
			}
		})
	}
}
