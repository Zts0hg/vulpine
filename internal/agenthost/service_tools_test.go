package agenthost

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/session"
	"github.com/Zts0hg/vulpine/internal/tools"
)

/* serviceStep defines one deterministic OpenAI-compatible tool call. */
type serviceStep struct {
	name string
	args string
}

/*
TestServiceParentStopsDescendants runs a tool that exits before its own
background writer. Only a task-owned process group can stop the writer.
*/
func TestServiceParentStopsDescendants(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell fixture")
	}
	results := make(chan string, 1)
	cfg := embeddedConfig(t, serviceToolsEndpoint(t, []serviceStep{{"bash", `{"command":"./launch"}`}, {"bash", `{"command":"echo unowned > explicit &"}`}}, results))
	cfg.ProjectRoot = t.TempDir()
	cfg.AllowedTools = []string{"bash"}
	cfg.PermissionResponder = agent.PermissionResponderFunc(func(_ context.Context, r agent.PermissionRequest) (agent.PermissionResponse, error) {
		if r.CallID != "call-0" {
			t.Errorf("forbidden command requested approval: %s", r.Action)
		}
		return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
	})
	script := `#!/bin/bash
(
  touch started
  for i in {1..150}; do
    if test -f release; then touch late-write; exit; fi
    sleep 0.02
  done
) </dev/null >/dev/null 2>&1 &
while ! test -f started; do sleep 0.01; done
`
	if err := os.WriteFile(filepath.Join(cfg.WorkDir, "launch"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	h, err := NewService(t.Context(), cfg, ServiceOptions{StorageDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(t.Context())
	s, err := OpenServiceSession(t.Context(), h)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Run(t.Context(), agent.RunRequest{Prompt: "test"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cfg.WorkDir, "started")); err != nil {
		t.Fatalf("script did not run: %s", <-results)
	}
	serviceFile(t, cfg.WorkDir, "release", "")
	time.Sleep(200 * time.Millisecond)
	for _, file := range []string{"late-write", "explicit"} {
		if _, err := os.Stat(filepath.Join(cfg.WorkDir, file)); !os.IsNotExist(err) {
			t.Errorf("unmanaged process wrote %s", file)
		}
	}
}

/* TestServiceSkillStopsDescendants checks each shell phase after a successful ownership check. */
func TestServiceSkillStopsDescendants(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell fixture")
	}
	for _, source := range []string{"project", "granted", "scenario"} {
		for _, mode := range []string{"inline", "fork"} {
			t.Run(source+"/"+mode, func(t *testing.T) {
				final := make(chan string, 1)
				var endpoint string
				if source == "scenario" {
					endpoint = modelEndpoint(t, "scenario", make(chan modelObservation, 4)).URL
				} else {
					endpoint = serviceToolsEndpoint(t, []serviceStep{{"skill", `{"name":"probe"}`}}, final)
				}
				cfg := embeddedConfig(t, endpoint)
				cfg.ProjectRoot = t.TempDir()
				cfg.AllowedTools = nil
				cfg.PermissionResponder = agent.PermissionResponderFunc(func(context.Context, agent.PermissionRequest) (agent.PermissionResponse, error) {
					return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
				})
				opts := ServiceOptions{StorageDir: t.TempDir()}
				body := "---\ndescription: probe\ncontext: " + mode + "\nhooks:\n  before: ./launch before\n  after: ./launch after\n---\nInspect !`./launch embed`"
				switch source {
				case "project":
					serviceFile(t, cfg.ProjectRoot, ".vulpine/skills/probe/SKILL.md", body)
				case "granted":
					serviceFile(t, cfg.UserHome, ".vulpine/skills/probe/SKILL.md", body)
					opts.PersonalSkills = []string{"probe"}
				case "scenario":
					project := cfg
					project.WorkDir = cfg.ProjectRoot
					installSkillFixture(t, project, body)
				}
				script := `#!/bin/bash
(
  touch "$1-started"
  for i in {1..150}; do
    if test -f release; then touch "$1-late"; exit; fi
    sleep 0.02
  done
) </dev/null >/dev/null 2>&1 &
while ! test -f "$1-started"; do sleep 0.01; done
echo stdout-value
echo stderr-value >&2
`
				if err := os.WriteFile(filepath.Join(cfg.WorkDir, "launch"), []byte(script), 0700); err != nil {
					t.Fatal(err)
				}
				h, err := NewService(t.Context(), cfg, opts)
				if err != nil {
					t.Fatal(err)
				}
				defer h.Close(t.Context())
				s, err := OpenServiceSession(t.Context(), h)
				if err != nil {
					t.Fatal(err)
				}
				if source == "scenario" {
					_, err = s.InvokeScenario(t.Context(), agent.ScenarioRequest{EntryID: "guide:explain", Arguments: json.RawMessage(`[]`)}, nil)
				} else {
					_, err = s.Run(t.Context(), agent.RunRequest{Prompt: "probe"}, nil)
				}
				if err != nil {
					t.Fatal(err)
				}
				if err := CheckServiceSession(t.Context(), s); err != nil {
					t.Fatal(err)
				}
				serviceFile(t, cfg.WorkDir, "release", "")
				time.Sleep(200 * time.Millisecond)
				for _, phase := range []string{"embed", "before", "after"} {
					if _, err := os.Stat(filepath.Join(cfg.WorkDir, phase+"-started")); err != nil {
						t.Errorf("missing %s execution: %v", phase, err)
					}
					if _, err := os.Stat(filepath.Join(cfg.WorkDir, phase+"-late")); !os.IsNotExist(err) {
						t.Errorf("%s wrote after handoff", phase)
					}
				}
				if source != "scenario" {
					output := <-final
					expected := "Inspect stdout-value"
					if mode == "fork" {
						expected = "child report"
					}
					if !strings.Contains(output, expected) || strings.Contains(output, "stderr-value") {
						t.Errorf("skill output = %q", output)
					}
				}
			})
		}
	}
}

/* TestServiceSkillRejectsBackgroundBeforeApproval rejects the entire plan before any hook runs. */
func TestServiceSkillRejectsBackgroundBeforeApproval(t *testing.T) {
	final := make(chan string, 1)
	cfg := embeddedConfig(t, serviceToolsEndpoint(t, []serviceStep{
		{"skill", `{"name":"unsafe-before"}`}, {"skill", `{"name":"unsafe-after"}`}, {"skill", `{"name":"unsafe-embed"}`},
		{"skill", `{"name":"unsafe-words"}`}, {"skill", `{"name":"unsafe-script"}`},
	}, final))
	cfg.ProjectRoot = t.TempDir()
	cfg.AllowedTools = []string{"skill"}
	cfg.PermissionResponder = agent.PermissionResponderFunc(func(_ context.Context, r agent.PermissionRequest) (agent.PermissionResponse, error) {
		t.Errorf("forbidden skill requested approval: %s", r.Action)
		return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
	})
	serviceFile(t, cfg.ProjectRoot, ".vulpine/skills/unsafe-before/SKILL.md", "---\nhooks:\n  before: printf denied &\n---\n!`touch side-effect`")
	serviceFile(t, cfg.ProjectRoot, ".vulpine/skills/unsafe-after/SKILL.md", "---\nhooks:\n  after: printf denied &\n---\n!`touch side-effect`")
	serviceFile(t, cfg.ProjectRoot, ".vulpine/skills/unsafe-words/SKILL.md", "!\x60compgen -W '$(printf denied &)'\x60")
	serviceFile(t, cfg.ProjectRoot, ".vulpine/skills/unsafe-script/SKILL.md", "!\x60bash -c \"\\\"timeout\\\" 1 printf denied\"\x60")
	serviceFile(t, cfg.UserHome, ".vulpine/skills/unsafe-embed/SKILL.md", "---\nhooks:\n  before: touch side-effect\n---\n!`printf denied &`")
	project := cfg
	project.WorkDir = cfg.ProjectRoot
	installSkillFixture(t, project, "---\nhooks:\n  after: printf denied &\n---\nInspect !`touch side-effect`")
	h, err := NewService(t.Context(), cfg, ServiceOptions{StorageDir: t.TempDir(), PersonalSkills: []string{"unsafe-embed"}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(t.Context())
	s, err := OpenServiceSession(t.Context(), h)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Run(t.Context(), agent.RunRequest{Prompt: "probe"}, nil); err != nil {
		t.Fatal(err)
	}
	if out := <-final; strings.Count(out, "rejected background") != 5 {
		t.Errorf("unexpected tool results %s", out)
	}
	if result, err := s.InvokeScenario(t.Context(), agent.ScenarioRequest{EntryID: "guide:explain", Arguments: json.RawMessage(`[]`)}, nil); err == nil || result.Failure == nil || result.Failure.Code != agent.CodePermissionDenied {
		t.Errorf("scenario accepted forbidden hook: %+v err=%v", result, err)
	}
	if _, err := os.Stat(filepath.Join(cfg.WorkDir, "side-effect")); !os.IsNotExist(err) {
		t.Errorf("forbidden skill plan started: %v", err)
	}
}

/* TestServiceSkillInvocationBeforeApproval permits approval only for a runnable skill. */
func TestServiceSkillInvocationBeforeApproval(t *testing.T) {
	final := make(chan string, 1)
	cfg := embeddedConfig(t, serviceToolsEndpoint(t, []serviceStep{
		{"skill", `{"name":"inline"}`}, {"skill", `{"name":"restricted-alias"}`},
		{"skill", `{"name":"disabled"}`}, {"skill", `{"name":"disabled-alias"}`},
		{"skill", `{"name":"missing"}`}, {"skill", `{"name":"restricted-fork"}`},
	}, final))
	cfg.ProjectRoot = t.TempDir()
	cfg.AllowedTools = []string{"skill", "read_file"}
	serviceFile(t, cfg.ProjectRoot, ".vulpine/skills/inline/SKILL.md", "---\nallowed-tools: [read_file]\naliases: [restricted-alias]\n---\nForbidden inline")
	serviceFile(t, cfg.ProjectRoot, ".vulpine/skills/disabled/SKILL.md", "---\ndisable-model-invocation: true\naliases: [disabled-alias]\n---\nForbidden disabled")
	serviceFile(t, cfg.ProjectRoot, ".vulpine/skills/restricted-fork/SKILL.md", "---\ncontext: fork\nallowed-tools: [read_file]\n---\nInspect files")
	var approved []string
	cfg.PermissionResponder = agent.PermissionResponderFunc(func(_ context.Context, r agent.PermissionRequest) (agent.PermissionResponse, error) {
		approved = append(approved, r.Action)
		return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
	})
	h, err := NewService(t.Context(), cfg, ServiceOptions{StorageDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(t.Context())
	s, err := OpenServiceSession(t.Context(), h)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Run(t.Context(), agent.RunRequest{Prompt: "probe"}, nil); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(approved, []string{"skill restricted-fork"}) {
		t.Errorf("unexpected approval requests: %q", approved)
	}
	out := <-final
	if strings.Count(out, "tool capability denied") != 5 || strings.Count(out, "context: fork") != 2 ||
		strings.Count(out, "not model-invocable") != 2 || !strings.Contains(out, "unknown skill") || !strings.Contains(out, "child report") {
		t.Errorf("unexpected skill results: %s", out)
	}
}

/* serviceToolsEndpoint responds by tool result count and records the final model input. */
func serviceToolsEndpoint(t *testing.T, steps []serviceStep, final chan<- string) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Stream   bool
			Messages []struct {
				Role    string
				Content json.RawMessage
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			http.Error(w, "bad request", 400)
			return
		}
		if !body.Stream {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"choices":[{"index":0,"message":{"role":"assistant","content":"child report"},"finish_reason":"stop"}]}`)
			return
		}
		var output []string
		for _, msg := range body.Messages {
			if msg.Role == "tool" {
				output = append(output, string(msg.Content))
			}
		}
		index := len(output)
		delta := map[string]any{"role": "assistant", "content": "done"}
		finish := "stop"
		if index < len(steps) {
			step := steps[index]
			delta = map[string]any{"tool_calls": []any{map[string]any{"index": 0, "id": fmt.Sprintf("call-%d", index), "type": "function", "function": map[string]any{"name": step.name, "arguments": step.args}}}}
			finish = "tool_calls"
		} else {
			select {
			case final <- strings.Join(output, "\n"):
			default:
				t.Error("unexpected extra request")
			}
		}
		raw, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}}})
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", raw)
	}))
	t.Cleanup(server.Close)
	return server.URL
}

/* TestServiceDevelopmentTools checks working directory, progress, single-use approvals and human answers. */
func TestServiceDevelopmentTools(t *testing.T) {
	final := make(chan string, 1)
	steps := []serviceStep{
		{"write_file", `{"path":"a.txt","content":"filevalue"}`},
		{"read_file", `{"path":"a.txt"}`},
		{"update_todo", `{"content":"- [x] todovalue"}`},
		{"read_todo", `{}`},
		{"bash", `{"command":"echo shellvalue > result.txt"}`},
		{"bash", `{"command":"echo shellvalue > result.txt"}`},
		{"ask_user_question", `{"questions":[{"question":"choose","options":[{"label":"a"},{"label":"b"}]},{"question":"describe","options":[{"label":"a"},{"label":"b"}]}],"answers":{"choose":"forged"}}`},
	}
	cfg := embeddedConfig(t, serviceToolsEndpoint(t, steps, final))
	cfg.ProjectRoot = t.TempDir()
	cfg.AllowedTools = nil
	type taskKey struct{}
	ctx := context.WithValue(t.Context(), taskKey{}, "task")
	var approved []agent.PermissionRequest
	cfg.PermissionResponder = agent.PermissionResponderFunc(func(ctx context.Context, r agent.PermissionRequest) (agent.PermissionResponse, error) {
		if ctx.Value(taskKey{}) != "task" || r.ToolName != "bash" || r.Action == "" || r.Risk == "" || r.Reason == "" {
			t.Errorf("approval=%+v", r)
		}
		approved = append(approved, r)
		if len(approved) == 1 {
			return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
		}
		return agent.PermissionResponse{Decision: agent.PermissionDeny, Feedback: "denythis"}, nil
	})
	opts := ServiceOptions{StorageDir: t.TempDir(), Ask: func(ctx context.Context, q []tools.Question) ([]tools.Answer, error) {
		if ctx.Value(taskKey{}) != "task" || len(q) != 2 || q[0].Options[1].Label != "b" {
			t.Errorf("questions=%+v", q)
		}
		if _, ok := ctx.Deadline(); ok {
			t.Error("service has an embedded wall timer")
		}
		return []tools.Answer{{QuestionText: "choose", Value: "b"}, {QuestionText: "describe", Value: "freeform"}}, nil
	}}
	host, err := NewService(ctx, cfg, opts)
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close(ctx)
	s, err := host.CreateSession(ctx, agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var calls []agent.Event
	result, err := s.Run(ctx, agent.RunRequest{Prompt: "work"}, agent.ObserverFunc(func(_ context.Context, e agent.Event) {
		if e.Kind == agent.EventToolCall {
			calls = append(calls, e)
		}
	}))
	if err != nil || result.FinalMessage != "done" || len(calls) != len(steps) || len(approved) != 2 {
		t.Fatalf("result=%+v err=%v events=%+v approvals=%+v", result, err, calls, approved)
	}
	for i, e := range calls {
		if e.RunID != result.RunID || e.SessionID != s.Info().ID || e.Name != steps[i].name {
			t.Fatalf("wrong event: %+v", e)
		}
	}
	output := <-final
	for _, needle := range []string{"filevalue", "todovalue", "denythis", "freeform"} {
		if !strings.Contains(output, needle) {
			t.Errorf("missing %q in %q", needle, output)
		}
	}
	if strings.Contains(output, "forged") {
		t.Error("accepted a model-supplied answer")
	}
	if data, err := os.ReadFile(filepath.Join(cfg.WorkDir, "result.txt")); err != nil || !strings.Contains(string(data), "shellvalue") {
		t.Fatalf("shell output=%q err=%v", data, err)
	}
	if _, err := os.Stat(filepath.Join(cfg.ProjectRoot, "result.txt")); !os.IsNotExist(err) {
		t.Fatal("changed the project checkout")
	}
}

/* TestServiceChildToolPairs checks the child model's next request after a mixed-ID batch. */
func TestServiceChildToolPairs(t *testing.T) {
	for _, step := range []serviceStep{
		{"delegate_task", `{"task":"read both files","read_only":true}`},
		{"skill", `{"name":"probe"}`},
	} {
		t.Run(step.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Stream   bool
					Messages []struct {
						Role    string
						Content json.RawMessage
						Calls   []struct{ ID string } `json:"tool_calls"`
						Result  string                `json:"tool_call_id"`
					}
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
					http.Error(w, "invalid request", http.StatusBadRequest)
					return
				}
				n := requests.Add(1)
				if body.Stream != (n == 1 || n == 4) {
					t.Errorf("request %d: stream=%v", n, body.Stream)
				}
				w.Header().Set("Content-Type", "application/json")
				switch n {
				case 1:
					w.Header().Set("Content-Type", "text/event-stream")
					fmt.Fprintf(w, "data: "+`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"type":"function","id":"parent","function":{"name":%q,"arguments":%q}}]},"finish_reason":"tool_calls"}]}`+"\n\ndata: [DONE]\n\n", step.name, step.args)
				case 2:
					fmt.Fprint(w, `{"choices":[{"index":0,"message":{"role":"assistant","tool_calls":[
						{"type":"function","function":{"name":"read_file","arguments":"{\"path\":\"a.txt\"}"}},
						{"type":"function","id":"read-b","function":{"name":"read_file","arguments":"{\"path\":\"b.txt\"}"}}
					]},"finish_reason":"tool_calls"}]}`)
				case 3:
					fmt.Fprint(w, `{"choices":[{"index":0,"message":{"role":"assistant","content":"child report"},"finish_reason":"stop"}]}`)
					i := len(body.Messages) - 3
					if i < 0 || body.Messages[i].Role != "assistant" || len(body.Messages[i].Calls) != 2 {
						t.Error("missing child tool batch before the two results")
						return
					}
					calls := body.Messages[i].Calls
					if calls[0].ID == "" || calls[0].ID == "read-b" || calls[1].ID != "read-b" {
						t.Errorf("child call IDs = %q", calls)
					}
					for j, want := range []string{"first-value", "second-value"} {
						got := body.Messages[i+1+j]
						if got.Role != "tool" || got.Result != calls[j].ID || !strings.Contains(string(got.Content), want) {
							t.Errorf("child result %d: role=%q id=%q content=%s", j, got.Role, got.Result, got.Content)
						}
					}
				case 4:
					w.Header().Set("Content-Type", "text/event-stream")
					fmt.Fprint(w, "data: "+`{"choices":[{"index":0,"delta":{"role":"assistant","content":"done"},"finish_reason":"stop"}]}`+"\n\ndata: [DONE]\n\n")
				default:
					http.Error(w, "unexpected request", http.StatusBadRequest)
				}
			}))
			defer server.Close()
			cfg := embeddedConfig(t, server.URL)
			cfg.ProjectRoot = t.TempDir()
			cfg.AllowedTools = []string{step.name, "read_file"}
			cfg.PermissionResponder = agent.PermissionResponderFunc(func(context.Context, agent.PermissionRequest) (agent.PermissionResponse, error) {
				return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
			})
			serviceFile(t, cfg.ProjectRoot, ".vulpine/skills/probe/SKILL.md", "---\ncontext: fork\n---\nRead both files")
			serviceFile(t, cfg.WorkDir, "a.txt", "first-value")
			serviceFile(t, cfg.WorkDir, "b.txt", "second-value")
			h, err := NewService(t.Context(), cfg, ServiceOptions{StorageDir: t.TempDir()})
			if err != nil {
				t.Fatal(err)
			}
			defer h.Close(t.Context())
			s, err := OpenServiceSession(t.Context(), h)
			if err != nil {
				t.Fatal(err)
			}
			if result, err := s.Run(t.Context(), agent.RunRequest{Prompt: "inspect"}, nil); err != nil || result.FinalMessage != "done" || requests.Load() != 4 {
				t.Fatalf("result=%+v err=%v requests=%d", result, err, requests.Load())
			}
		})
	}
}

/* TestServiceDelegationPreservesPrivateStorage verifies child tools stay inside the same permission scope. */
func TestServiceDelegationPreservesPrivateStorage(t *testing.T) {
	type taskKey struct{}
	ctx := context.WithValue(t.Context(), taskKey{}, "current controller")
	cfg := embeddedConfig(t, approvalIdentityEndpoint(t).URL)
	cfg.ProjectRoot = t.TempDir()
	snapshot := llmconfig.ResolvedConfig{Protocol: "openai", Auth: "api-key", Model: "test-model", BaseURL: cfg.Models[0].BaseURL, ProviderID: "selected", SettingsProviderID: "configured", APIKey: "fixture-key", APIKeySource: "stored", APIKeyRef: "fixture-ref", ImageInput: "disabled"}
	cfg.Models = nil
	cfg.AllowedTools = []string{"delegate_task", "host_echo"}
	var approvals []string
	cfg.PermissionResponder = agent.PermissionResponderFunc(func(ctx context.Context, r agent.PermissionRequest) (agent.PermissionResponse, error) {
		if ctx.Value(taskKey{}) != "current controller" {
			t.Error("child lost controller context")
		}
		resources := runResourcesFrom(ctx)
		if resources == nil || resources.model != snapshot || resources.provider.(interface{ ImageInput() string }).ImageInput() != "disabled" {
			t.Error("service lost the resolved model or image policy")
		}
		approvals = append(approvals, r.ToolName)
		return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
	})
	var child agent.ToolCall
	cfg.Tools = []agent.ToolRegistration{{Definition: agent.ToolDefinition{Name: "host_echo", InputSchema: json.RawMessage(`{"type":"object"}`)}, Execute: func(_ context.Context, r agent.ToolCall) (agent.ToolResult, error) {
		child = r
		return agent.ToolResult{Text: "done"}, nil
	}}}
	opts := ServiceOptions{StorageDir: t.TempDir(), ResolvedModel: &snapshot}
	h, err := NewService(ctx, cfg, opts)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(ctx)
	s, err := h.CreateSession(ctx, agent.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.Run(ctx, agent.RunRequest{Prompt: "delegate"}, nil)
	if err != nil || r.FinalMessage != "done" || child.SessionID == "" || child.SessionID == s.Info().ID || !slices.Contains(approvals, "host_echo") {
		t.Fatalf("result=%+v err=%v child=%+v approvals=%v", r, err, child, approvals)
	}
	if _, err := session.NewFileStoreWithHome(cfg.WorkDir, cfg.UserHome).Open(session.ID(child.SessionID)); err == nil {
		t.Fatal("child appeared in the ordinary session store")
	}
	if _, err := session.NewFileStoreWithHome(cfg.WorkDir, opts.StorageDir).Open(session.ID(child.SessionID)); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(ctx); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenServiceSession(ctx, h)
	if err != nil || reopened.Info().ID != s.Info().ID {
		t.Fatalf("delegation damaged session identity: %v", err)
	}
}

/* TestServiceDeniesBroadOrMissingApproval prevents a stale grant from surviving transfer. */
func TestServiceDeniesBroadOrMissingApproval(t *testing.T) {
	for _, mode := range []string{"unavailable", "session-grant", "outside-ceiling"} {
		t.Run(mode, func(t *testing.T) {
			requests := make(chan toolRequest, 8)
			cfg := embeddedConfig(t, toolEndpoint(t, "host_echo", requests).URL)
			cfg.ProjectRoot = t.TempDir()
			if mode != "outside-ceiling" {
				cfg.AllowedTools = nil
			}
			cfg.Tools = []agent.ToolRegistration{{Definition: agent.ToolDefinition{Name: "host_echo", InputSchema: json.RawMessage(`{"type":"object"}`)}, Execute: func(_ context.Context, _ agent.ToolCall) (agent.ToolResult, error) {
				t.Error("executed without a single-use approval")
				return agent.ToolResult{Text: "ran"}, nil
			}}}
			if mode != "unavailable" {
				cfg.PermissionResponder = agent.PermissionResponderFunc(func(context.Context, agent.PermissionRequest) (agent.PermissionResponse, error) {
					if mode == "outside-ceiling" {
						t.Error("ineligible operation requested approval")
					}
					return agent.PermissionResponse{Decision: agent.PermissionAllowSession}, nil
				})
			}
			h, err := NewService(t.Context(), cfg, ServiceOptions{StorageDir: t.TempDir()})
			if err != nil {
				t.Fatal(err)
			}
			defer h.Close(t.Context())
			s, err := h.CreateSession(t.Context(), agent.SessionOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.Run(t.Context(), agent.RunRequest{Prompt: mode}, nil); err != nil {
				t.Fatal(err)
			}
		})
	}
}

/*
TestServiceSkillForkUsesCurrentScope exercises a package's explicit skill
entry through the same service host as ordinary tool invocations.
*/
func TestServiceSkillForkUsesCurrentScope(t *testing.T) {
	ctx := t.Context()
	cfg := embeddedConfig(t, modelEndpoint(t, "fork", make(chan modelObservation, 4)).URL)
	cfg.ProjectRoot = t.TempDir()
	project := cfg
	project.WorkDir = cfg.ProjectRoot
	installSkillFixture(t, project, "---\ncontext: fork\nagent: general-purpose\n---\nInspect [$0]")
	decision := agent.PermissionAllowSession
	cfg.PermissionResponder = agent.PermissionResponderFunc(func(context.Context, agent.PermissionRequest) (agent.PermissionResponse, error) {
		return agent.PermissionResponse{Decision: decision}, nil
	})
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
	request := agent.ScenarioRequest{EntryID: "guide:explain", Arguments: json.RawMessage(`["item"]`)}
	if denied, err := s.InvokeScenario(ctx, request, nil); err == nil || denied.Failure == nil || denied.Failure.Code != agent.CodePermissionDenied || len(denied.Runs) != 0 {
		t.Fatalf("expected single-use approval requirement: %+v %v", denied, err)
	}
	decision = agent.PermissionAllowOnce
	result, err := s.InvokeScenario(ctx, request, nil)
	if err != nil || len(result.Runs) != 1 {
		t.Fatalf("fork: %+v %v", result, err)
	}
	if _, err := session.NewFileStoreWithHome(cfg.WorkDir, opts.StorageDir).Open(session.ID(result.Runs[0].SessionID)); err != nil {
		t.Fatal(err)
	}
}
