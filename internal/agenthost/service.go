package agenthost

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/schema"
	"github.com/Zts0hg/vulpine/internal/session"
	"github.com/Zts0hg/vulpine/internal/slash"
	"github.com/Zts0hg/vulpine/internal/tools"
)

/*
ServiceOptions supplies a private storage namespace and project-specific grants.
An omitted or empty grant list never enables personal resources.
*/
type ServiceOptions struct {
	/* StorageDir is a private absolute directory owned by the service. */
	StorageDir string
	/* RuntimeID pins published worktrees to the conversation created at admission. */
	RuntimeID string
	/* ResolvedModel fixes the existing local provider selection including
	credential provenance, redirect policy and image capabilities. */
	ResolvedModel *llmconfig.ResolvedConfig
	/* PersonalSkills names user skills authorized for this project. */
	PersonalSkills []string
	/* PersonalMCP names user MCP definitions authorized for this project. */
	PersonalMCP []string
	/* PersonalPackages names authorized packages installed in the user scope. */
	PersonalPackages []string
	/* Ask routes the current task's clarification to its controller. */
	Ask func(context.Context, []tools.Question) ([]tools.Answer, error)
}

/* serviceAsker forwards requests with the invoking task's context. */
type serviceAsker func(context.Context, []tools.Question) ([]tools.Answer, error)

func (ask serviceAsker) Ask(ctx context.Context, q []tools.Question) ([]tools.Answer, error) {
	return ask(ctx, q)
}

/*
PrepareServiceSession initializes private history before the coordinator publishes
the chat binding. Model, package and tool setup remains lazy until first use.
*/
func PrepareServiceSession(workDir, storage string) (string, error) {
	if !filepath.IsAbs(workDir) || !filepath.IsAbs(storage) {
		return "", errors.New("absolute service paths are required")
	}
	if err := os.MkdirAll(filepath.Dir(storage), 0700); err != nil {
		return "", err
	}
	if err := os.Mkdir(storage, 0700); err != nil {
		return "", err
	}
	stored, err := session.NewServiceStore(workDir, storage).Create(session.CreateOptions{Source: session.SOURCEService, WorkDir: workDir})
	if err != nil {
		return "", err
	}
	return string(stored.ID), nil
}

/*
NewService binds the existing runtime to an independently owned worktree.
The host's scheduler owns deadlines and the service process remains the only
writer during both remote tasks and local control.
*/
func NewService(ctx context.Context, config agent.Config, options ServiceOptions) (agent.Host, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if config.UserHome == "" || config.WorkDir == "" || config.ProjectRoot == "" {
		return nil, errors.New("service user home, project root and working directory are required")
	}
	if !filepath.IsAbs(options.StorageDir) {
		return nil, errors.New("service storage requires an absolute directory")
	}
	if options.RuntimeID == "" {
		if err := os.MkdirAll(options.StorageDir, 0700); err != nil {
			return nil, err
		}
	}
	info, err := os.Lstat(options.StorageDir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("service storage requires a directory without a symlink")
	}
	for _, dir := range []string{config.WorkDir, config.UserHome, config.ProjectRoot} {
		other, err := os.Stat(dir)
		if err != nil {
			return nil, err
		}
		if os.SameFile(info, other) {
			return nil, errors.New("service storage requires a separate directory")
		}
	}
	options.PersonalSkills = slices.Clone(options.PersonalSkills)
	options.PersonalMCP = slices.Clone(options.PersonalMCP)
	options.PersonalPackages = slices.Clone(options.PersonalPackages)
	if options.ResolvedModel != nil {
		model := *options.ResolvedModel
		options.ResolvedModel = &model
	}
	c, err := composeHost(ctx, config, &options)
	if err != nil {
		return nil, publicFailure(err, agent.CodeInvalidConfiguration, "construct", "", "")
	}
	return &host{composition: c, sessions: make(map[string]*embeddedSession)}, nil
}

/*
OpenServiceSession creates a new conversation only for an unused store.
The service application never chooses a runtime session ID from channel input.
*/
func OpenServiceSession(ctx context.Context, candidate agent.Host) (agent.Session, error) {
	h, ok := candidate.(*host)
	if !ok || h == nil || h.composition.service == nil {
		return nil, errors.New("a service host is required")
	}
	h.serviceMu.Lock()
	defer h.serviceMu.Unlock()
	id, err := h.composition.store.ServiceID()
	if err != nil {
		return nil, err
	}
	if saved := h.composition.service.RuntimeID; saved != "" && string(id) != saved {
		return nil, errors.New("service history does not match the published session")
	}
	return h.open(ctx, string(id), agent.SessionOptions{})
}

/*
CheckServiceSession excludes concurrent operations while verifying that a
control transfer leaves the same durable writer ready for another run.
*/
func CheckServiceSession(ctx context.Context, candidate agent.Session) error {
	s, ok := candidate.(*embeddedSession)
	if !ok || s == nil || s.host.composition.service == nil {
		return errors.New("a service session is required")
	}
	operation, err := s.begin(ctx)
	if err != nil {
		return err
	}
	defer s.end()
	if failure := s.core.Services().(*sessionResources).shellFailure; failure != nil {
		return failure
	}
	id, err := s.host.composition.store.ServiceID()
	if err != nil {
		return errors.Join(vulpineruntime.ErrSessionRecoveryRequired, err)
	}
	if string(id) != s.Info().ID {
		return errors.New("service session identity mismatch")
	}
	return s.core.CheckServiceHandoff(operation)
}

/* skillRegistry separates the configuration source from the execution directory. */
func (c *composition) skillRegistry() *slash.Registry {
	if c.service == nil {
		return slash.NewRegistry(c.config.WorkDir).WithUserHome(c.config.UserHome)
	}
	return slash.NewServiceRegistry(c.config.WorkDir, c.config.ProjectRoot, c.config.UserHome, c.service.PersonalSkills)
}

/*
ServiceHistory returns display-safe conversation lines from an admitted session.
Internal tool results and metadata are not user messages.
*/
func ServiceHistory(info agent.SessionInfo) ([]string, error) {
	if info.Directory == "" || info.ID == "" {
		return nil, errors.New("a service session is required")
	}
	log := session.NewMessageLog(&session.StoredSession{RootDir: info.Directory, Source: session.SOURCEService})
	records, err := log.LoadRecords()
	if err != nil {
		return nil, err
	}
	var lines []string
	for i := 0; i < len(records); i++ {
		r := records[i]
		i += len(session.SavedToolResults(records[i:]))
		if r.IsMeta || r.IsCompactSummary || r.Message.ToolCallID != "" || (r.Message.Role != schema.RoleUser && r.Message.Role != schema.RoleAssistant) {
			continue
		}
		if content := r.HumanContent(); strings.TrimSpace(content) != "" {
			lines = append(lines, fmt.Sprintf("%s: %s", r.Message.Role, content))
		}
	}
	return lines, nil
}
