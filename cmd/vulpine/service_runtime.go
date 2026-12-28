package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/agenthost"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/llmresolve"
	"github.com/Zts0hg/vulpine/internal/mcpintegration"
	"github.com/Zts0hg/vulpine/internal/service"
	"github.com/Zts0hg/vulpine/internal/tools"
)

/* serviceRuntime owns one worktree's host across control transfers. */
type serviceRuntime struct {
	mu               sync.Mutex
	project, workDir string
	host             agent.Host
	session          agent.Session
}

/* serviceModel retains the selected provider and its user-run preference until restart. */
type serviceModel struct {
	resolved llmconfig.ResolvedConfig
	effort   string
}

/*
prepareServiceModel checks the local login and saved protocol preference
before starting the channel. No connection, refresh or fallback is attempted.
*/
func prepareServiceModel(home string, model llmconfig.ResolvedConfig) (serviceModel, error) {
	if err := agenthost.ValidateServiceModel(home, model); err != nil {
		return serviceModel{}, err
	}
	if err := llmresolve.CheckLogin(context.Background(), home, model, nil); err != nil {
		return serviceModel{}, errors.New("selected model login is unavailable, run vulpine config login")
	}
	var cfg vulpineConfig
	applyPersistedEffort(home, &cfg, model)
	if err := validateEffortConfig(&cfg, model); err != nil {
		return serviceModel{}, fmt.Errorf("invalid llm.effort.%s in settings.json, choose a supported value or auto", model.Protocol)
	}
	return serviceModel{resolved: model, effort: cfg.EffortOverride}, nil
}

/*
newServiceRunner keeps the scheduler's cancellation and turn policy for both controllers.
Shutdown runs after the coordinator and local connections have drained.
*/
func newServiceRunner(home, dir string, cfg service.Config, model serviceModel) (service.Runner, func(context.Context, service.Session) error, func() error) {
	var sessions sync.Map
	lock := func(ctx context.Context, s service.Session, create bool) (*serviceRuntime, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		project, ok := cfg.Projects[s.Project]
		if !ok || s.RuntimeID == "" || !project.MatchesRoot(s.Root) || s.Archived || !filepath.IsAbs(s.Dir) || !filepath.IsLocal(s.ID) || filepath.Base(s.ID) != s.ID || s.ID == "." {
			return nil, errors.New("invalid service session")
		}
		value, found := sessions.Load(s.ID)
		if !found {
			if !create {
				return nil, errors.New("service session has not been opened")
			}
			value, _ = sessions.LoadOrStore(s.ID, &serviceRuntime{project: s.Project, workDir: s.Dir})
		}
		runtime := value.(*serviceRuntime)
		if runtime.project != s.Project || runtime.workDir != s.Dir || !runtime.mu.TryLock() {
			return nil, errors.New("service session unavailable")
		}
		if runtime.session != nil && runtime.session.Info().ID != s.RuntimeID {
			runtime.mu.Unlock()
			return nil, errors.New("service session identity mismatch")
		}
		return runtime, nil
	}
	check := func(ctx context.Context, s service.Session) error {
		runtime, err := lock(ctx, s, false)
		if err != nil {
			return err
		}
		defer runtime.mu.Unlock()
		if err := agenthost.CheckServiceSession(ctx, runtime.session); err != nil {
			return errors.New("service history is not ready for handoff")
		}
		return nil
	}
	run := func(ctx context.Context, s service.Session, prompt string, interact service.Interact) (string, error) {
		runtime, err := lock(ctx, s, true)
		if err != nil {
			return "", err
		}
		defer runtime.mu.Unlock()
		// Check only the original login when a queued task actually starts.
		// Reading local history does not use a provider.
		if prompt != "" {
			if err := llmresolve.CheckLogin(ctx, home, model.resolved, nil); err != nil {
				return "", errors.New("selected model login is unavailable, run vulpine config login")
			}
		}
		if runtime.host == nil {
			project := cfg.Projects[s.Project]
			/* Project receipts bind the saved canonical path, even when a
			   different spelling in the current config names the same directory. */
			root, err := service.CanonicalProjectRoot(s.Root)
			if err != nil || !project.MatchesRoot(root) {
				return "", errors.New("invalid service session")
			}
			config := agent.Config{UserHome: home, WorkDir: s.Dir, ProjectRoot: root, DefaultModel: "service", PermissionResponder: agent.PermissionResponderFunc(servicePermission)}
			opts := agenthost.ServiceOptions{RuntimeID: s.RuntimeID, StorageDir: filepath.Join(dir, "runtime", s.ID), ResolvedModel: &model.resolved, PersonalSkills: project.PersonalSkills, PersonalMCP: project.PersonalMCP, PersonalPackages: project.PersonalPackages, Ask: serviceQuestions}
			host, err := agenthost.NewService(ctx, config, opts)
			if err != nil {
				return "", errors.New("service runtime initialization failed")
			}
			session, err := agenthost.OpenServiceSession(ctx, host)
			if err != nil {
				_ = host.Close(context.WithoutCancel(ctx))
				return "", errors.New("service session recovery failed")
			}
			runtime.host, runtime.session = host, session
		}
		/* A live session caches its conversation. Both controllers must
		   verify the saved copy before reading it or appending another turn. */
		if err := agenthost.CheckServiceSession(ctx, runtime.session); err != nil {
			return "", errors.New("service history unavailable")
		}
		if prompt == "" {
			lines, err := agenthost.ServiceHistory(runtime.session.Info())
			if err != nil {
				return "", errors.New("service history unavailable")
			}
			return strings.Join(lines, "\n"), nil
		}
		task, cancel := context.WithCancel(ctx)
		defer cancel()
		task = context.WithValue(task, serviceControllerKey{}, serviceController{interact: interact, cancel: cancel})
		if interact != nil {
			task = mcpintegration.WithCallFailureObserver(task, func() {
				_, _ = interact(ctx, service.Message{Kind: "mcp_uncertain"})
			})
		}
		req := agent.RunRequest{Prompt: prompt, Options: agent.RunOptions{MaxTurns: &cfg.MaxTurns, Effort: model.effort}}
		result, err := runtime.session.Run(task, req, agent.ObserverFunc(func(_ context.Context, e agent.Event) {
			if e.Kind == agent.EventToolCall && interact != nil {
				if _, err := interact(task, service.Message{Kind: "progress", Text: e.Name}); err != nil {
					cancel()
				}
			}
		}))
		if err := task.Err(); err != nil {
			return "", err
		}
		if err != nil || result.Status != agent.StatusSucceeded {
			return "", errors.New("service task failed")
		}
		return result.FinalMessage, nil
	}
	closeAll := func() error {
		var failure error
		sessions.Range(func(_, value any) bool {
			runtime := value.(*serviceRuntime)
			if runtime.host != nil {
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				if err := runtime.host.Close(ctx); err != nil {
					failure = errors.New("service runtime cleanup failed")
				}
				cancel()
			}
			return true
		})
		return failure
	}
	return run, check, closeAll
}

/* serviceControllerKey scopes all nested tool interactions to a single admitted run. */
type serviceControllerKey struct{}
type serviceController struct {
	interact service.Interact
	cancel   context.CancelFunc
}

/* serviceInteraction fails closed if the initiating controller disappears. */
func serviceInteraction(ctx context.Context, m service.Message) (service.Message, error) {
	if err := ctx.Err(); err != nil {
		return service.Message{}, err
	}
	controller, ok := ctx.Value(serviceControllerKey{}).(serviceController)
	if !ok || controller.interact == nil {
		return service.Message{}, errors.New("controller unavailable")
	}
	response, err := controller.interact(ctx, m)
	if err != nil {
		controller.cancel()
		return service.Message{}, errors.New("controller disconnected")
	}
	return response, ctx.Err()
}

func servicePermission(ctx context.Context, r agent.PermissionRequest) (agent.PermissionResponse, error) {
	text := fmt.Sprintf("操作：%s\n风险：%s\n原因：%s", r.Action, r.Risk, r.Reason)
	response, err := serviceInteraction(ctx, service.Message{Kind: "approval", Text: text})
	if err != nil {
		return agent.PermissionResponse{}, err
	}
	switch response.Op {
	case "allow":
		return agent.PermissionResponse{Decision: agent.PermissionAllowOnce}, nil
	case "deny":
		return agent.PermissionResponse{Decision: agent.PermissionDeny, Feedback: response.Text}, nil
	default:
		return agent.PermissionResponse{}, errors.New("invalid approval")
	}
}

func serviceQuestions(ctx context.Context, questions []tools.Question) ([]tools.Answer, error) {
	answers := make([]tools.Answer, 0, len(questions))
	for _, question := range questions {
		m := service.Message{Kind: "question", Text: question.Prompt}
		// One action consumes the request. For multiple choices, list the
		// options and collect the complete answer in the existing text field.
		if question.MultiSelect {
			m.Text += "\n可多选，请一次提交所有选项名称，或输入其他答案。"
		}
		for _, option := range question.Options {
			if !question.MultiSelect {
				m.Options = append(m.Options, option.Label)
			}
			if question.MultiSelect || option.Description != "" {
				m.Text += "\n• " + option.Label
				if option.Description != "" {
					m.Text += " — " + option.Description
				}
			}
		}
		response, err := serviceInteraction(ctx, m)
		if err != nil {
			return nil, err
		}
		if response.Op != "answer" || strings.TrimSpace(response.Text) == "" {
			return nil, errors.New("invalid answer")
		}
		answers = append(answers, tools.Answer{QuestionText: question.Prompt, Value: response.Text})
	}
	return answers, nil
}
