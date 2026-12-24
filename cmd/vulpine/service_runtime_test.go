package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/agenthost"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/service"
	"github.com/Zts0hg/vulpine/internal/settings"
	"github.com/Zts0hg/vulpine/internal/tools"
)

/* bindTestHistory prepares the same identity as a published worktree. */
func bindTestHistory(t *testing.T, dir string, s *service.Session) {
	t.Helper()
	id, err := agenthost.PrepareServiceSession(s.Dir, filepath.Join(dir, "runtime", s.ID))
	if err != nil {
		t.Fatal(err)
	}
	s.RuntimeID = id
}

/*
TestServiceRunnerRetainsStoredKeyDestination uses two local origins to
verify that provider redirects retain the selected credential policy.
*/
func TestServiceRunnerRetainsStoredKeyDestination(t *testing.T) {
	for _, protocol := range []string{"openai", "claude"} {
		t.Run(protocol, func(t *testing.T) {
			var redirected, submitted atomic.Int32
			other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				redirected.Add(1)
				http.Error(w, "unexpected", http.StatusBadRequest)
			}))
			defer other.Close()
			endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				submitted.Add(1)
				http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
			}))
			defer endpoint.Close()
			home, dir := t.TempDir(), t.TempDir()
			s := service.Session{ID: "current", Project: "p", Root: t.TempDir(), Dir: t.TempDir()}
			bindTestHistory(t, dir, &s)
			cfg := service.Config{Projects: map[string]service.Project{"p": {Root: s.Root}}}
			model := llmconfig.ResolvedConfig{Protocol: protocol, Model: "test", Auth: "api-key", BaseURL: endpoint.URL, APIKey: "fixture-credential", APIKeySource: "stored", ImageInput: "disabled"}
			ref, err := settings.StoreKey(home, llmconfig.Profile{Protocol: protocol, BaseURL: endpoint.URL}, model.APIKey)
			if err != nil {
				t.Fatal(err)
			}
			model.APIKeyRef = ref
			run, _, closeHost := newServiceRunner(home, dir, cfg, serviceModel{resolved: model})
			defer closeHost()
			_, err = run(t.Context(), s, "start", nil)
			if err == nil || submitted.Load() == 0 || redirected.Load() != 0 {
				t.Fatalf("model requests=%d, redirected=%d, err=%v", submitted.Load(), redirected.Load(), err)
			}
			before := submitted.Load()
			if err := settings.RemoveKey(home, ref); err != nil {
				t.Fatal(err)
			}
			for _, id := range []string{"current", "new"} {
				s.ID = id
				if id == "new" {
					bindTestHistory(t, dir, &s)
				}
				if _, err := run(t.Context(), s, "after logout", nil); err == nil || submitted.Load() != before {
					t.Errorf("session %s after logout: requests=%d, expected=%d, err=%v", id, submitted.Load(), before, err)
				}
			}
			if _, err := run(t.Context(), s, "", nil); err != nil || submitted.Load() != before {
				t.Errorf("history after logout: requests=%d, err=%v", submitted.Load(), err)
			}
		})
	}
}

/*
TestServiceRunnerRejectsStaleReplies prevents controller loss during a tool
call from converting a late answer or an approval into authority.
*/
func TestServiceRunnerRejectsStaleReplies(t *testing.T) {
	for _, kind := range []string{"approval", "question"} {
		t.Run(kind, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			interact := func(_ context.Context, m service.Message) (service.Message, error) {
				if m.Kind != kind {
					t.Fatalf("interaction=%q", m.Kind)
				}
				if kind == "approval" {
					cancel()
					return service.Message{Op: "allow"}, nil
				}
				return service.Message{Op: "answer", Text: "late"}, errors.New("sensitive connection details")
			}
			ctx = context.WithValue(ctx, serviceControllerKey{}, serviceController{interact: interact, cancel: cancel})
			if kind == "approval" {
				result, err := servicePermission(ctx, agent.PermissionRequest{ToolName: "bash"})
				if err == nil || result.Decision == agent.PermissionAllowOnce {
					t.Fatal("accepted stale approval")
				}
			} else {
				answers, err := serviceQuestions(ctx, []tools.Question{{Prompt: "choose"}})
				if err == nil || answers != nil || strings.Contains(err.Error(), "sensitive") {
					t.Fatalf("answers=%v err=%v", answers, err)
				}
			}
			if ctx.Err() == nil {
				t.Fatal("task still running after control loss")
			}
		})
	}
}

// TestServiceQuestionChoices verifies a single deliberate response for a multi-select prompt.
func TestServiceQuestionChoices(t *testing.T) {
	options := []tools.Option{{Label: "lint", Description: "check style"}, {Label: "test", Description: "run tests"}}
	for _, multi := range []bool{true, false} {
		q := tools.Question{Prompt: "Checks?", Options: options, MultiSelect: multi}
		value := "lint"
		if multi {
			value = "lint, test"
		}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		interact := func(_ context.Context, m service.Message) (service.Message, error) {
			if m.Kind != "question" || !strings.Contains(m.Text, q.Prompt) {
				t.Fatal(m)
			}
			for _, opt := range options {
				if !strings.Contains(m.Text, opt.Label) || !strings.Contains(m.Text, opt.Description) {
					t.Errorf("missing choice details: %+v", m)
				}
			}
			if multi {
				if !strings.Contains(m.Text, "多选") || len(m.Options) > 0 {
					t.Error("first click could submit an incomplete choice", m)
				}
			} else if !slices.Equal(m.Options, []string{"lint", "test"}) {
				t.Fatal("missing single choices", m)
			}
			return service.Message{Op: "answer", Text: value}, nil
		}
		ctx = context.WithValue(ctx, serviceControllerKey{}, serviceController{interact: interact, cancel: cancel})
		answers, err := serviceQuestions(ctx, []tools.Question{q})
		if err != nil || len(answers) != 1 || answers[0].QuestionText != q.Prompt || answers[0].Value != value {
			t.Fatalf("answers=%v err=%v", answers, err)
		}
	}
}

/* TestServiceRunnerRoutesCurrentController exercises one host across remote and local runs. */
func TestServiceRunnerRoutesCurrentController(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		i := requests.Add(1)
		var request map[string]json.RawMessage
		if err := json.Unmarshal(body, &request); err != nil {
			t.Error(err)
		}
		wantEffort := `"high"`
		if i == 5 {
			wantEffort = ""
		}
		if got := string(request["reasoning_effort"]); got != wantEffort {
			t.Errorf("request %d: reasoning_effort = %q, want %q", i, got, wantEffort)
		}
		delta := map[string]any{"role": "assistant", "content": "complete"}
		finish := "stop"
		switch i {
		case 1, 3:
			name, args := "ask_user_question", `{"questions":[{"question":"choose","options":[{"label":"a"},{"label":"b"}]}]}`
			if i == 3 {
				name, args = "bash", `{"command":"echo wrote > output.txt"}`
			}
			delta = map[string]any{"tool_calls": []any{map[string]any{"index": 0, "id": fmt.Sprintf("call-%d", i), "type": "function", "function": map[string]any{"name": name, "arguments": args}}}}
			finish = "tool_calls"
		case 2:
			if !strings.Contains(string(body), "custom response") {
				t.Error("missing controller reply")
			}
		case 5:
			if !strings.Contains(string(body), "remote instruction") || !strings.Contains(string(body), "local instruction") {
				t.Error("runtime state was not resumed")
			}
		}
		raw, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}}})
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", raw)
	}))
	defer server.Close()
	home, dir := t.TempDir(), t.TempDir()
	s := service.Session{ID: "unique", Project: "shared", Root: t.TempDir(), Dir: t.TempDir()}
	bindTestHistory(t, dir, &s)
	cfg := service.Config{Projects: map[string]service.Project{s.Project: {Root: s.Root}}}
	resolved := llmconfig.ResolvedConfig{Model: "test", Protocol: "openai", Auth: "none", BaseURL: server.URL}
	writeSettings(t, home, map[string]any{"llm": map[string]any{"effort": map[string]string{"openai": " HIGH ", "claude": "max"}}})
	model, err := prepareServiceModel(home, resolved)
	if err != nil {
		t.Fatal(err)
	}
	run, check, closeAll := newServiceRunner(home, dir, cfg, model)
	writeSettings(t, home, map[string]any{"llm": map[string]any{"effort": map[string]string{"openai": "auto"}}})
	ctx := t.Context()
	var progress []string
	remote := func(ctx context.Context, m service.Message) (service.Message, error) {
		if m.Kind == "progress" {
			progress = append(progress, m.Text)
			return service.Message{}, nil
		}
		if m.Kind != "question" || m.Text != "choose" || !slices.Equal(m.Options, []string{"a", "b"}) {
			t.Errorf("wrong remote interaction: %+v", m)
		}
		return service.Message{Op: "answer", Text: "custom response"}, nil
	}
	local := func(ctx context.Context, m service.Message) (service.Message, error) {
		if m.Kind == "progress" {
			progress = append(progress, m.Text)
			return service.Message{}, nil
		}
		if m.Kind != "approval" || !strings.Contains(m.Text, "output.txt") || !strings.Contains(m.Text, "风险") || !strings.Contains(m.Text, "原因") {
			t.Errorf("wrong local approval: %+v", m)
		}
		return service.Message{Op: "allow"}, nil
	}
	for _, step := range []struct {
		prompt   string
		interact service.Interact
	}{{"remote instruction", remote}, {"local instruction", local}} {
		text, err := run(ctx, s, step.prompt, step.interact)
		if err != nil || text != "complete" {
			t.Fatalf("result %q err=%v", text, err)
		}
	}
	if !slices.Contains(progress, "ask_user_question") || !slices.Contains(progress, "bash") {
		t.Errorf("progress=%q", progress)
	}
	if data, err := os.ReadFile(filepath.Join(s.Dir, "output.txt")); err != nil || string(data) != "wrote\n" {
		t.Errorf("worktree file=%q err=%v", data, err)
	}
	if err := check(ctx, s); err != nil {
		t.Fatal(err)
	}
	if err := closeAll(); err != nil {
		t.Fatal(err)
	}
	model, err = prepareServiceModel(home, resolved)
	if err != nil {
		t.Fatal(err)
	}
	run, check, closeAll = newServiceRunner(home, dir, cfg, model)
	defer closeAll()
	history, err := run(ctx, s, "", nil)
	if err != nil || requests.Load() != 4 || !strings.Contains(history, "remote instruction") || !strings.Contains(history, "local instruction") || strings.Contains(history, "custom response") {
		t.Fatalf("history=%q err=%v requests=%d", history, err, requests.Load())
	}
	histories, err := filepath.Glob(filepath.Join(dir, "runtime", s.ID, "sessions", "*", "messages.jsonl"))
	if err != nil || len(histories) != 1 {
		t.Fatalf("stored histories=%q err=%v", histories, err)
	}
	original, err := os.ReadFile(histories[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, corruption := range [][]byte{nil, []byte("{"), []byte("{}\n")} {
		if err := os.WriteFile(histories[0], corruption, 0600); err != nil {
			t.Fatal(err)
		}
		if err := check(ctx, s); err == nil {
			t.Fatal("accepted return after history loss")
		}
	}
	if err := os.WriteFile(histories[0], original, 0600); err != nil {
		t.Fatal(err)
	}
	if err := check(ctx, s); err != nil || requests.Load() != 4 {
		t.Fatalf("check replayed the model or did not recover: %v", err)
	}
	if text, err := run(ctx, s, "continue", remote); err != nil || text != "complete" || requests.Load() != 5 {
		t.Fatalf("resumed result %q err=%v", text, err)
	}
}

// TestServiceInterruptedQuestion resumes a real cancelled tool call with a strict local provider.
func TestServiceInterruptedQuestion(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		if requests.Add(1) == 1 {
			call := map[string]any{"index": 0, "id": "ask-1", "type": "function", "function": map[string]any{
				"name": "ask_user_question", "arguments": `{"questions":[{"question":"choose","options":[{"label":"a"},{"label":"b"}]}]}`,
			}}
			delta, _ := json.Marshal(map[string]any{"role": "assistant", "tool_calls": []any{call}})
			fmt.Fprintf(w, "data: {\"choices\":[{\"index\":0,\"delta\":%s,\"finish_reason\":\"tool_calls\"}]}\n\ndata: [DONE]\n\n", delta)
			return
		}
		var request struct {
			Messages []struct {
				Role    string
				Content json.RawMessage
				Calls   []struct{ ID string } `json:"tool_calls"`
				Result  string                `json:"tool_call_id"`
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			return
		}
		calls, results := 0, 0
		for _, m := range request.Messages {
			if calls != results && m.Role != "tool" {
				t.Errorf("received %s before the interrupted tool result", m.Role)
				http.Error(w, "unpaired tool call", http.StatusBadRequest)
				return
			}
			if len(m.Calls) == 1 && m.Calls[0].ID == "ask-1" {
				calls++
			}
			if m.Role == "tool" && m.Result == "ask-1" && bytes.Contains(m.Content, []byte("未确认")) {
				results++
			}
		}
		if calls != 1 || results != 1 {
			t.Errorf("call count %d, interruption count %d", calls, results)
		}
		fmt.Fprint(w, "data: "+`{"choices":[{"index":0,"delta":{"role":"assistant","content":"done"},"finish_reason":"stop"}]}`+"\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	home, dir := t.TempDir(), t.TempDir()
	s := service.Session{ID: "current", Project: "p", Root: t.TempDir(), Dir: t.TempDir(), Control: "remote"}
	bindTestHistory(t, dir, &s)
	cfg := service.Config{Projects: map[string]service.Project{s.Project: {Root: s.Root}}}
	model := serviceModel{resolved: llmconfig.ResolvedConfig{Model: "test", Protocol: "openai", Auth: "none", BaseURL: server.URL}}
	run, check, closeHost := newServiceRunner(home, dir, cfg, model)
	defer func() { _ = closeHost() }()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	questions := 0
	interrupt := func(_ context.Context, m service.Message) (service.Message, error) {
		if m.Kind == "question" {
			questions++
			cancel()
			return service.Message{}, context.Canceled
		}
		return service.Message{}, nil
	}
	if _, err := run(ctx, s, "first task", interrupt); !errors.Is(err, context.Canceled) || questions != 1 {
		t.Fatalf("questions=%d err=%v", questions, err)
	}
	for _, controller := range []string{"local", "remote"} {
		s.Control = controller
		if controller == "remote" {
			if err := closeHost(); err != nil {
				t.Fatal(err)
			}
			run, check, closeHost = newServiceRunner(home, dir, cfg, model)
		}
		if text, err := run(t.Context(), s, "continue "+controller, interrupt); err != nil || text != "done" {
			t.Fatalf("%s: response=%q err=%v", controller, text, err)
		}
		if err := check(t.Context(), s); err != nil {
			t.Fatal(err)
		}
	}
	if questions != 1 || requests.Load() != 3 {
		t.Fatalf("questions=%d requests=%d", questions, requests.Load())
	}
}

// TestServiceProviderToolPairs checks mixed call IDs on the wire, including after a restart.
func TestServiceProviderToolPairs(t *testing.T) {
	for _, mode := range []string{"complete", "interrupted"} {
		t.Run(mode, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				n := requests.Add(1)
				if n == 1 {
					var calls []map[string]any
					for i, name := range []string{"first", "second"} {
						args := fmt.Sprintf(`{"questions":[{"question":%q,"options":[{"label":"a"},{"label":"b"}]}]}`, name)
						calls = append(calls, map[string]any{"index": i, "type": "function", "function": map[string]string{"name": "ask_user_question", "arguments": args}})
					}
					calls[1]["id"] = "ask-2"
					raw, _ := json.Marshal(calls)
					fmt.Fprintf(w, "data: "+`{"choices":[{"index":0,"delta":{"role":"assistant","tool_calls":%s},"finish_reason":"tool_calls"}]}`+"\n\ndata: [DONE]\n\n", raw)
					return
				}
				var request struct {
					Messages []struct {
						Role    string
						Content json.RawMessage
						Calls   []struct{ ID string } `json:"tool_calls"`
						Result  string                `json:"tool_call_id"`
					}
				}
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Error(err)
					return
				}
				batches, results, prompts := 0, 0, 0
				for i, m := range request.Messages {
					if m.Role == "user" && bytes.Contains(m.Content, []byte("resume task")) {
						prompts++
					}
					if m.Role == "tool" {
						results++
					}
					if len(m.Calls) == 0 {
						continue
					}
					batches++
					if m.Role != "assistant" || len(m.Calls) != 2 || i+2 >= len(request.Messages) {
						t.Errorf("request %d: malformed batch at %d", n, i)
						continue
					}
					if m.Calls[0].ID == "" || m.Calls[0].ID == "ask-2" || m.Calls[1].ID != "ask-2" {
						t.Errorf("request %d: invalid call IDs %q", n, m.Calls)
					}
					for j, want := range []string{"answer-first", "answer-second"} {
						if mode == "interrupted" {
							want = "未确认"
						}
						got := request.Messages[i+1+j]
						if got.Role != "tool" || got.Result != m.Calls[j].ID || !bytes.Contains(got.Content, []byte(want)) {
							t.Errorf("request %d result %d: role=%q id=%q content=%s", n, j, got.Role, got.Result, got.Content)
						}
					}
				}
				resumed := mode == "interrupted" || n == 3
				if batches != 1 || results != 2 || (resumed && prompts != 1) {
					t.Errorf("request %d: batches=%d results=%d prompts=%d", n, batches, results, prompts)
				}
				fmt.Fprint(w, "data: "+`{"choices":[{"index":0,"delta":{"role":"assistant","content":"done"},"finish_reason":"stop"}]}`+"\n\ndata: [DONE]\n\n")
			}))
			defer server.Close()
			home, dir := t.TempDir(), t.TempDir()
			s := service.Session{ID: "mixed", Project: "p", Root: t.TempDir(), Dir: t.TempDir(), Control: "remote"}
			bindTestHistory(t, dir, &s)
			cfg := service.Config{Projects: map[string]service.Project{s.Project: {Root: s.Root}}}
			model := serviceModel{resolved: llmconfig.ResolvedConfig{Model: "test", Protocol: "openai", Auth: "none", BaseURL: server.URL}}
			run, _, closeHost := newServiceRunner(home, dir, cfg, model)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var questions []string
			interact := func(_ context.Context, m service.Message) (service.Message, error) {
				if m.Kind != "question" {
					return service.Message{}, nil
				}
				questions = append(questions, m.Text)
				if mode == "interrupted" && m.Text == "second" {
					cancel()
					return service.Message{}, context.Canceled
				}
				return service.Message{Op: "answer", Text: "answer-" + m.Text}, nil
			}
			text, err := run(ctx, s, "start task", interact)
			if closeErr := closeHost(); closeErr != nil {
				t.Fatal(closeErr)
			}
			wantRequests := int32(3)
			if mode == "interrupted" {
				wantRequests = 2
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("expected cancellation, got %v", err)
				}
			} else if err != nil || text != "done" {
				t.Fatalf("initial response=%q err=%v", text, err)
			}
			run, _, closeHost = newServiceRunner(home, dir, cfg, model)
			defer closeHost()
			if text, err := run(t.Context(), s, "resume task", interact); err != nil || text != "done" {
				t.Fatalf("resume response=%q err=%v", text, err)
			}
			if !slices.Equal(questions, []string{"first", "second"}) || requests.Load() != wantRequests {
				t.Fatalf("questions=%q requests=%d", questions, requests.Load())
			}
		})
	}
}

// TestServiceFullToolOutputs checks the full files linked from live and restored tool previews.
func TestServiceFullToolOutputs(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	s := service.Session{ID: "outputs", Project: "p", Root: t.TempDir(), Dir: t.TempDir(), Control: "remote"}
	bindTestHistory(t, dir, &s)
	files := []string{"a", "b", "c", "d"}
	for _, name := range files {
		if err := os.WriteFile(filepath.Join(s.Dir, name+".txt"), []byte(strings.Repeat(name, 60_000)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		n := int(requests.Add(1))
		if n == 1 || n == 3 {
			var calls []map[string]any
			for i, name := range files[n-1 : n+1] {
				args := fmt.Sprintf(`{"path":"%s.txt"}`, name)
				call := map[string]any{"index": i, "type": "function", "function": map[string]string{"name": "read_file", "arguments": args}}
				if name == "d" {
					call["id"] = "unknown"
				}
				calls = append(calls, call)
			}
			raw, _ := json.Marshal(calls)
			fmt.Fprintf(w, "data: "+`{"choices":[{"index":0,"delta":{"role":"assistant","tool_calls":%s},"finish_reason":"tool_calls"}]}`+"\n\ndata: [DONE]\n\n", raw)
			return
		}
		var request struct {
			Messages []struct {
				Role    string
				Content json.RawMessage
				Calls   []struct{ ID string } `json:"tool_calls"`
				Result  string                `json:"tool_call_id"`
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			return
		}
		var ids []string
		results := 0
		for _, m := range request.Messages {
			for _, call := range m.Calls {
				ids = append(ids, call.ID)
			}
			if m.Role != "tool" {
				continue
			}
			i := results
			results++
			if i >= len(files) || i >= len(ids) || m.Result == "" || ids[i] != m.Result || (files[i] == "d" && m.Result != "unknown") {
				t.Errorf("request %d: unexpected result %d ID %q for calls %q", n, i, m.Result, ids)
				continue
			}
			var preview string
			if err := json.Unmarshal(m.Content, &preview); err != nil {
				t.Error(err)
				continue
			}
			_, tail, ok := strings.Cut(preview, "Full output saved to: ")
			path, _, _ := strings.Cut(tail, "\n")
			if !ok || filepath.Base(filepath.Dir(path)) != "tool-results" {
				t.Errorf("request %d: no full output for %s.txt", n, files[i])
				continue
			}
			data, err := os.ReadFile(path)
			if err != nil || string(data) != strings.Repeat(files[i], 60_000) {
				t.Errorf("request %d: %s.txt result %q links to incorrect content in %s, err=%v", n, files[i], m.Result, path, err)
			}
		}
		if want := min(n, len(files)); results != want || len(ids) != want {
			t.Errorf("request %d: calls=%q results=%d, want %d pairs", n, ids, results, want)
		}
		fmt.Fprint(w, "data: "+`{"choices":[{"index":0,"delta":{"role":"assistant","content":"done"},"finish_reason":"stop"}]}`+"\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	cfg := service.Config{Projects: map[string]service.Project{s.Project: {Root: s.Root}}}
	model := serviceModel{resolved: llmconfig.ResolvedConfig{Model: "test", Protocol: "openai", Auth: "none", BaseURL: server.URL}}
	for _, prompt := range []string{"first batch", "second batch", "resume"} {
		run, _, closeHost := newServiceRunner(home, dir, cfg, model)
		text, err := run(t.Context(), s, prompt, nil)
		if closeErr := closeHost(); closeErr != nil {
			t.Fatal(closeErr)
		}
		if err != nil || text != "done" {
			t.Fatalf("%s: response=%q err=%v", prompt, text, err)
		}
	}
	if requests.Load() != 5 {
		t.Fatalf("requests=%d, want 5", requests.Load())
	}
}

// TestServiceRestoredSummary verifies a restored summary cannot hide the next user turn.
func TestServiceRestoredSummary(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		if requests.Add(1) > 1 && (!bytes.Contains(data, []byte("confirmed summary")) || !bytes.Contains(data, []byte("next instruction"))) {
			t.Error("provider did not receive the summary and current instruction together")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: "+`{"choices":[{"index":0,"delta":{"role":"assistant","content":"done"},"finish_reason":"stop"}]}`+"\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	ctx := t.Context()
	home, dir := t.TempDir(), t.TempDir()
	s := service.Session{ID: "saved", Project: "p", Root: t.TempDir(), Dir: t.TempDir()}
	bindTestHistory(t, dir, &s)
	cfg := service.Config{Projects: map[string]service.Project{s.Project: {Root: s.Root}}}
	model := serviceModel{resolved: llmconfig.ResolvedConfig{Model: "test", Protocol: "openai", Auth: "none", BaseURL: server.URL}}
	run, _, closeHost := newServiceRunner(home, dir, cfg, model)
	if _, err := run(ctx, s, "original", nil); err != nil {
		t.Fatal(err)
	}
	if err := closeHost(); err != nil {
		t.Fatal(err)
	}
	paths, err := filepath.Glob(filepath.Join(dir, "runtime", s.ID, "sessions", "*", "messages.jsonl"))
	if err != nil || len(paths) != 1 {
		t.Fatal(paths, err)
	}
	path := paths[0]
	history, err := os.ReadFile(path)
	if err != nil || bytes.Count(history, []byte("\n")) != 2 {
		t.Fatal("missing original turns", err)
	}
	write := func(log []byte, covered int) {
		t.Helper()
		if err := os.WriteFile(path, log, 0600); err != nil {
			t.Fatal(err)
		}
		state := fmt.Sprintf(`{"summary":"confirmed summary","covered_until_seq":%d}`, covered)
		if err := os.WriteFile(filepath.Join(filepath.Dir(path), "compact_state.json"), []byte(state), 0600); err != nil {
			t.Fatal(err)
		}
	}
	run, check, closeHost := newServiceRunner(home, dir, cfg, model)
	defer closeHost()
	for _, tc := range []struct {
		log     []byte
		covered int
	}{{nil, 0}, {history, 2}, {history, -1}} {
		write(tc.log, tc.covered)
		if _, err := run(ctx, s, "", nil); err == nil {
			t.Error("display accepted invalid coverage", tc.covered)
		}
		if err := check(ctx, s); err == nil {
			t.Error("handoff accepted invalid coverage", tc.covered)
		}
		if _, err := run(ctx, s, "blocked", nil); err == nil || requests.Load() != 1 {
			t.Fatal("executed with inconsistent coverage", tc.covered, requests.Load())
		}
	}
	write(history, 1)
	if reply, err := run(ctx, s, "next instruction", nil); err != nil || reply != "done" || requests.Load() != 2 {
		t.Fatal("valid summary failed", reply, err, requests.Load())
	}
}

/* TestServiceRunnerRequiresSavedHistory checks both controllers with and without a live cache. */
func TestServiceRunnerRequiresSavedHistory(t *testing.T) {
	for _, state := range []string{"cold", "live"} {
		for _, controller := range []string{"local", "remote"} {
			t.Run(state+"/"+controller, func(t *testing.T) {
				var requests atomic.Int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					requests.Add(1)
					w.Header().Set("Content-Type", "text/event-stream")
					fmt.Fprint(w, "data: "+`{"choices":[{"index":0,"delta":{"role":"assistant","content":"done"},"finish_reason":"stop"}]}`+"\n\ndata: [DONE]\n\n")
				}))
				defer server.Close()
				ctx := t.Context()
				dir := t.TempDir()
				s := service.Session{ID: "current", Project: "p", Root: t.TempDir(), Dir: t.TempDir(), Control: "remote"}
				bindTestHistory(t, dir, &s)
				cfg := service.Config{Projects: map[string]service.Project{s.Project: {Root: s.Root}}}
				model := llmconfig.ResolvedConfig{Model: "test", Protocol: "openai", Auth: "none", BaseURL: server.URL}
				home := t.TempDir()
				run, check, closeHost := newServiceRunner(home, dir, cfg, serviceModel{resolved: model})
				defer func() { _ = closeHost() }()
				if text, err := run(ctx, s, "first turn", nil); err != nil || text != "done" || requests.Load() != 1 {
					t.Fatalf("initial run %q, err=%v, requests=%d", text, err, requests.Load())
				}
				paths, err := filepath.Glob(filepath.Join(dir, "runtime", s.ID, "sessions", "*", "messages.jsonl"))
				if err != nil || len(paths) != 1 {
					t.Fatalf("history paths %q, err=%v", paths, err)
				}
				original, err := os.ReadFile(paths[0])
				if err != nil || !bytes.Contains(original, []byte("first turn")) {
					t.Fatalf("missing first turn, err=%v", err)
				}
				if state == "cold" {
					if err := closeHost(); err != nil {
						t.Fatal(err)
					}
					run, check, closeHost = newServiceRunner(home, dir, cfg, serviceModel{resolved: model})
				}
				s.Control = controller
				unexpected := func(_ context.Context, m service.Message) (service.Message, error) {
					t.Errorf("unexpected tool interaction %q", m.Kind)
					return service.Message{}, errors.New("unexpected interaction")
				}
				blocked := func(s service.Session) {
					t.Helper()
					if controller == "local" {
						if _, err := run(ctx, s, "", nil); err == nil {
							t.Fatal("read inconsistent history during takeover")
						}
					}
					if err := check(ctx, s); err == nil {
						t.Fatal("handoff accepted inconsistent history")
					}
					if text, err := run(ctx, s, "blocked", unexpected); err == nil || text != "" || requests.Load() != 1 {
						t.Fatalf("executed with inconsistent history: %q, err=%v, requests=%d", text, err, requests.Load())
					}
				}
				for _, id := range []string{"", "other"} {
					wrong := s
					wrong.RuntimeID = id
					blocked(wrong)
				}
				storage := filepath.Join(dir, "runtime", s.ID)
				for _, missing := range []string{filepath.Join(storage, "sessions"), storage, filepath.Dir(storage)} {
					if err := os.Rename(missing, missing+".bak"); err != nil {
						t.Fatal(err)
					}
					blocked(s)
					if _, err := os.Lstat(missing); !errors.Is(err, os.ErrNotExist) {
						t.Fatalf("recreated missing runtime %s: %v", missing, err)
					}
					if err := os.Rename(missing+".bak", missing); err != nil {
						t.Fatal(err)
					}
				}
				for _, damaged := range [][]byte{nil, original[:bytes.IndexByte(original, '\n')+1], bytes.TrimSuffix(original, []byte("\n")), bytes.ReplaceAll(original, []byte("first turn"), []byte("other turn"))} {
					if err := os.WriteFile(paths[0], damaged, 0600); err != nil {
						t.Fatal(err)
					}
					blocked(s)
					if data, err := os.ReadFile(paths[0]); err != nil || !bytes.Equal(data, damaged) {
						t.Fatalf("modified damaged history, err=%v", err)
					}
				}
				if err := os.WriteFile(paths[0], original, 0600); err != nil {
					t.Fatal(err)
				}
				if text, err := run(ctx, s, "continue", nil); err != nil || text != "done" || requests.Load() != 2 {
					t.Fatalf("resumed run %q, err=%v, requests=%d", text, err, requests.Load())
				}
				if err := check(ctx, s); err != nil {
					t.Fatal(err)
				}
			})
		}
	}

}

/* TestServiceRunnerRestoresProjectRoot checks history and handoff for older records. */
func TestServiceRunnerRestoresProjectRoot(t *testing.T) {
	dir, root := t.TempDir(), t.TempDir()
	s := service.Session{ID: "saved", Project: "p", Root: root + "/.", Dir: t.TempDir()}
	bindTestHistory(t, dir, &s)
	cfg := service.Config{Projects: map[string]service.Project{"p": {Root: root}}}
	model := serviceModel{resolved: llmconfig.ResolvedConfig{Model: "test", Protocol: "openai", Auth: "none", BaseURL: "http://127.0.0.1:1"}}
	run, check, closeHost := newServiceRunner(t.TempDir(), dir, cfg, model)
	defer closeHost()
	if _, err := run(t.Context(), s, "", nil); err != nil {
		t.Fatal(err)
	}
	if err := check(t.Context(), s); err != nil {
		t.Fatal(err)
	}
	s.Root = t.TempDir()
	if _, err := run(t.Context(), s, "", nil); err == nil || check(t.Context(), s) == nil {
		t.Fatal("accepted a different project root")
	}
}

/* TestServiceRunnerProjectRootCase checks whether a case change still names the saved project. */
func TestServiceRunnerProjectRootCase(t *testing.T) {
	parent, dir := t.TempDir(), t.TempDir()
	s := service.Session{ID: "saved", Project: "p", Root: filepath.Join(parent, "Project"), Dir: t.TempDir()}
	if err := os.Mkdir(s.Root, 0700); err != nil {
		t.Fatal(err)
	}
	bindTestHistory(t, dir, &s)
	configured := filepath.Join(parent, "project")
	err := os.Mkdir(configured, 0700)
	if err != nil && !errors.Is(err, os.ErrExist) {
		t.Fatal(err)
	}
	sameRoot := errors.Is(err, os.ErrExist)
	cfg := service.Config{Projects: map[string]service.Project{s.Project: {Root: configured}}}
	model := serviceModel{resolved: llmconfig.ResolvedConfig{Model: "test", Protocol: "openai", Auth: "none", BaseURL: "http://127.0.0.1:1"}}
	run, check, closeHost := newServiceRunner(t.TempDir(), dir, cfg, model)
	defer closeHost()
	_, historyErr := run(t.Context(), s, "", nil)
	handoffErr := check(t.Context(), s)
	if (historyErr == nil) != sameRoot || (handoffErr == nil) != sameRoot {
		t.Fatalf("same root = %t, history error = %v, handoff error = %v", sameRoot, historyErr, handoffErr)
	}
}

/*
TestServiceRunnerProjectReceipt checks that restarting under another spelling
of the same directory preserves only the saved project's installation.
*/
func TestServiceRunnerProjectReceipt(t *testing.T) {
	home, parent, dir := t.TempDir(), t.TempDir(), t.TempDir()
	root := filepath.Join(parent, "Project")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	installTUIScenarioFixture(t, home, root, "worker")
	s := service.Session{ID: "saved", Project: "p", Root: root, Dir: t.TempDir()}
	bindTestHistory(t, dir, &s)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct{ Tools json.RawMessage }
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		available := bytes.Contains(request.Tools, []byte(`"fxp_fixture__echo"`))
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "data: "+`{"choices":[{"index":0,"delta":{"role":"assistant","content":"%t"},"finish_reason":"stop"}]}`+"\n\ndata: [DONE]\n\n", available)
	}))
	defer server.Close()
	model := serviceModel{resolved: llmconfig.ResolvedConfig{Model: "test", Protocol: "openai", Auth: "none", BaseURL: server.URL}}
	check := func(t *testing.T, home, configured string, saved service.Session, want bool) {
		t.Helper()
		cfg := service.Config{Projects: map[string]service.Project{saved.Project: {Root: configured}}}
		run, _, closeHost := newServiceRunner(home, dir, cfg, model)
		got, err := run(t.Context(), saved, "check project tool", nil)
		if err := errors.Join(err, closeHost()); err != nil || got != fmt.Sprint(want) {
			t.Errorf("saved %q configured %q: tool advertised = %q, want %t, err=%v", saved.Root, configured, got, want, err)
		}
	}
	check(t, home, root, s, true)
	check(t, t.TempDir(), root, s, false)
	legacy := s
	legacy.Root = root + "/."
	check(t, home, root, legacy, true)
	t.Run("legacy link before parent", func(t *testing.T) {
		child, link := filepath.Join(root, "child"), filepath.Join(parent, "link")
		if err := os.Mkdir(child, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(child, link); err != nil {
			t.Skip(err)
		}
		legacy.Root = link + "/.."
		check(t, home, root, legacy, true)
	})
	alias := filepath.Join(parent, "project")
	if _, err := os.Stat(alias); errors.Is(err, os.ErrNotExist) {
		return
	} else if err != nil {
		t.Fatal(err)
	}
	check(t, home, alias, s, true)
	other := service.Session{ID: "other", Project: "p", Root: alias, Dir: t.TempDir()}
	bindTestHistory(t, dir, &other)
	// Some filesystems return one canonical spelling for both input paths.
	installedRoot, err := service.CanonicalProjectRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	otherRoot, err := service.CanonicalProjectRoot(alias)
	if err != nil {
		t.Fatal(err)
	}
	check(t, home, root, other, installedRoot == otherRoot)
}

/* TestServiceRunnerRejectsInvalidBindings checks failure reporting before model effects. */
func TestServiceRunnerRejectsInvalidBindings(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	dir := t.TempDir()
	s := service.Session{ID: "safe", Project: "p", Root: t.TempDir(), Dir: t.TempDir()}
	bindTestHistory(t, dir, &s)
	cfg := service.Config{Projects: map[string]service.Project{"p": {Root: s.Root}}}
	model := llmconfig.ResolvedConfig{Model: "test", Protocol: "openai", BaseURL: "secret-data", APIKey: "secret-data"}
	run, _, closeAll := newServiceRunner(t.TempDir(), dir, cfg, serviceModel{resolved: model})
	defer closeAll()
	cancel()
	if _, err := run(ctx, s, "start", nil); !errors.Is(err, context.Canceled) {
		t.Fatal("canceled task admitted")
	}
	for _, id := range []string{"../invalid", "safe"} {
		s.ID = id
		text, err := run(t.Context(), s, "start", nil)
		if err == nil || strings.Contains(text+err.Error(), "secret-data") {
			t.Fatalf("result=%q err=%v", text, err)
		}
	}
}

/* TestValidateServiceModel checks local configuration without a model request. */
func TestValidateServiceModel(t *testing.T) {
	home := t.TempDir()
	model := llmconfig.ResolvedConfig{Protocol: "openai", Model: "test", Auth: "none", BaseURL: "http://127.0.0.1:1"}
	if selected, err := prepareServiceModel(home, model); err != nil || selected.effort != "" {
		t.Fatalf("unconfigured effort = %q, err = %v", selected.effort, err)
	}
	for _, endpoint := range []string{"secret-data", "https://secret-data:secret-data@host.example", "file:///secret-data", "https://:80", "http://bad.host:99999"} {
		model.BaseURL = endpoint
		if _, err := prepareServiceModel(home, model); err == nil || strings.Contains(err.Error(), "secret-data") {
			t.Fatalf("invalid endpoint result: %v", err)
		}
	}
	model = llmconfig.ResolvedConfig{Protocol: "openai-responses", Auth: "chatgpt", ChatGPTAccount: "absent", UserHome: home, Model: "test"}
	if _, err := prepareServiceModel(home, model); err == nil {
		t.Error("accepted missing ChatGPT registration")
	}
}

/* TestServiceRejectsInvalidEffort keeps rejected preferences out of startup errors. */
func TestServiceRejectsInvalidEffort(t *testing.T) {
	home := t.TempDir()
	model := llmconfig.ResolvedConfig{Protocol: "openai", Model: "test", Auth: "none", BaseURL: "http://127.0.0.1:1"}
	for _, value := range []string{"max", "sensitive-invalid-value"} {
		writeSettings(t, home, map[string]any{"llm": map[string]any{"effort": map[string]string{"openai": value, "claude": "max"}}})
		if _, err := prepareServiceModel(home, model); err == nil || !strings.Contains(err.Error(), "llm.effort.openai") || strings.Contains(err.Error(), value) {
			t.Errorf("invalid persisted effort: %v", err)
		}
	}
	model.Protocol = "claude"
	if selected, err := prepareServiceModel(home, model); err != nil || selected.effort != "max" {
		t.Fatalf("Claude effort = %q, err = %v", selected.effort, err)
	}
}
