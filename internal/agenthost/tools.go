package agenthost

import (
	"context"
	"fmt"
	"slices"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/childruntime"
	"github.com/Zts0hg/vulpine/internal/mcpintegration"
	"github.com/Zts0hg/vulpine/internal/packageloader"
	"github.com/Zts0hg/vulpine/internal/permission"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/slash"
	"github.com/Zts0hg/vulpine/internal/slash/skilltool"
	"github.com/Zts0hg/vulpine/internal/subagent"
	"github.com/Zts0hg/vulpine/internal/tools"
)

/* toolRegistry mounts all capabilities before policy decoration and the core's frozen execution snapshot. */
func (c *composition) toolRegistry(ctx context.Context, a vulpineruntime.RunAssembly, r *runResources) (tools.Registry, error) {
	services, ok := a.Services.(*sessionResources)
	if !ok {
		return nil, fmt.Errorf("embedded session resources are unavailable")
	}
	coordinator := c.approvals(services)
	registry := tools.NewRegistry()
	registry.Register(tools.NewReadFileTool(c.config.WorkDir).WithUserHome(c.config.UserHome))
	registry.Register(tools.NewWriteFileTool(c.config.WorkDir).WithUserHome(c.config.UserHome))
	if c.service != nil {
		registry.Register(tools.NewManagedBashTool(c.config.WorkDir, r.shell))
	} else {
		registry.Register(tools.NewBashTool(c.config.WorkDir))
	}
	registry.Register(tools.NewEditFileTool(c.config.WorkDir).WithUserHome(c.config.UserHome))
	registry.Register(tools.NewReadTodoTool(a.Session.RootDir))
	registry.Register(tools.NewUpdateTodoTool(a.Session.RootDir))
	childConfig := c.childConfig(childruntime.Config{Provider: r.provider, ProviderProtocol: r.model.Protocol, Model: r.model.Model, Effort: a.Spec.Effort, Services: a.Services, ParentTools: a.AllowedTools, Permission: coordinator, MaxTurns: a.Spec.MaxTurns})
	if c.service != nil && c.service.Ask != nil {
		registry.Register(tools.NewInteractiveQuestionTool(serviceAsker(c.service.Ask)))
	}
	registry.Register(subagent.NewTool(childruntime.New(childConfig), string(a.Session.ID)))
	fork := childruntime.NewForkRunner(childConfig, childruntime.ForkBinding{ParentSessionID: string(a.Session.ID), ParentRunID: string(a.Run.RunID)}, childruntime.ChildObservation{})
	var managed slash.ManagedShell
	newSkill := skilltool.NewSkillTool
	if c.service != nil {
		managed = r.shell.RunSkillShell
		newSkill = skilltool.NewServiceSkillTool
	}
	executor := slash.NewExecutor(slash.WithWorkDir(c.config.WorkDir), slash.WithForkRunner(fork), slash.WithManagedShell(managed))
	registry.Register(newSkill(services.skills, executor, func() string { return string(a.Session.ID) }))
	if err := mcpintegration.Mount(registry, a.Services); err != nil {
		return nil, err
	}
	if err := packageloader.MountForRun(registry, a.Services, string(a.Session.ID), string(a.Run.RunID)); err != nil {
		return nil, err
	}
	return permission.DecorateRegistry(registry, coordinator), nil
}

/* approvals keeps the same permission scope for tools and scenario preparation. */
func (c *composition) approvals(resources *sessionResources) *permission.Coordinator {
	return permission.NewCoordinator(permission.Config{State: resources.permission, Workspace: c.config.WorkDir, CWD: c.config.WorkDir, Approver: approvalResponder{responder: c.config.PermissionResponder, onceOnly: c.service != nil}})
}

/* childConfig binds both delegated and forked runs to the parent's storage and policy. */
func (c *composition) childConfig(config childruntime.Config) childruntime.Config {
	config.WorkDir = c.config.WorkDir
	config.HomeDir = c.config.UserHome
	config.ParentProfile = childruntime.ParentProfile(c.profile)
	if c.service != nil {
		config.SessionHome = c.service.StorageDir
	}
	return config
}

/* approvalResponder maps owned public responses into the existing exact-grant permission policy. */
type approvalResponder struct {
	responder agent.PermissionResponder
	onceOnly  bool
}

/* Approve never treats a missing or unsupported response as permission to execute. */
func (a approvalResponder) Approve(ctx context.Context, request permission.ApprovalRequest) (permission.UserDecision, error) {
	if a.responder == nil {
		return permission.UserDecision{}, fmt.Errorf("permission responder is unavailable")
	}
	identity, _ := tools.InvocationContextFrom(ctx)
	r := request.Request
	reason := request.ReviewerFailure
	if reason == "" {
		reason = r.Capabilities.Reason
	}
	response, err := a.responder.Respond(ctx, agent.PermissionRequest{SessionID: identity.SessionID, RunID: identity.RunID, CallID: r.ToolCall.ID, ToolName: r.ToolName, Arguments: slices.Clone(r.ToolCall.Arguments), Action: r.Action, Reason: reason, Risk: string(r.Risk), Source: string(r.Source), WorkDir: r.CWD, Workspace: r.Workspace})
	if err != nil {
		return permission.UserDecision{}, err
	}
	switch response.Decision {
	case agent.PermissionAllowOnce:
		return permission.UserDecision{Kind: permission.UserAllowOnce}, nil
	case agent.PermissionAllowSession:
		if a.onceOnly {
			return permission.UserDecision{}, fmt.Errorf("service approval permits a single call only")
		}
		return permission.UserDecision{Kind: permission.UserAllowSession}, nil
	case agent.PermissionDeny:
		if response.Feedback != "" {
			return permission.UserDecision{Kind: permission.UserDenyFeedback, Feedback: response.Feedback}, nil
		}
		return permission.UserDecision{Kind: permission.UserDeny}, nil
	default:
		return permission.UserDecision{}, fmt.Errorf("unsupported permission response %q", response.Decision)
	}
}
