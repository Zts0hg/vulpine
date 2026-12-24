package tools

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/Zts0hg/vulpine/internal/privatefile"
	"github.com/Zts0hg/vulpine/internal/toolpolicy"
)

func (t *ReadFileTool) AssessPermission(ctx toolpolicy.Context, args json.RawMessage) (toolpolicy.Assessment, error) {
	return assessFileCall(ctx, t.workDir, t.userHome, t.Name(), args, toolpolicy.EffectObserve, true, toolpolicy.RiskLow)
}

func (t *WriteFileTool) AssessPermission(ctx toolpolicy.Context, args json.RawMessage) (toolpolicy.Assessment, error) {
	return assessFileCall(ctx, t.workDir, t.userHome, t.Name(), args, toolpolicy.EffectMutate, false, toolpolicy.RiskMedium)
}

func (t *EditFileTool) AssessPermission(ctx toolpolicy.Context, args json.RawMessage) (toolpolicy.Assessment, error) {
	return assessFileCall(ctx, t.workDir, t.userHome, t.Name(), args, toolpolicy.EffectMutate, false, toolpolicy.RiskMedium)
}

/* assessFileCall checks the same target as Execute before classifying its workspace scope. */
func assessFileCall(ctx toolpolicy.Context, workDir, userHome, name string, args json.RawMessage, effect toolpolicy.Effect, readOnly bool, workspaceRisk toolpolicy.Risk) (toolpolicy.Assessment, error) {
	var input struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(args, &input); err != nil || strings.TrimSpace(input.Path) == "" {
		return humanOnlyAssessment(name, "invalid or missing file path"), nil
	}
	if privatefile.ProtectedAt(filepath.Join(workDir, input.Path), userHome) {
		return toolpolicy.Assessment{Behavior: toolpolicy.BehaviorDeny, Action: name, Reason: privatefile.ErrPrivate.Error(), RiskHint: toolpolicy.RiskHigh}, nil
	}
	workspace := firstPolicyValue(ctx.Workspace, workDir)
	cwd := firstPolicyValue(ctx.CWD, workDir, workspace)
	scope, ok := toolpolicy.PathScope(workspace, cwd, input.Path)
	if !ok {
		return humanOnlyAssessment(fmt.Sprintf("%s %s", name, input.Path), "file scope could not be proven"), nil
	}
	assessment := toolpolicy.Assessment{
		Behavior: toolpolicy.BehaviorFastAllow,
		Action:   fmt.Sprintf("%s %s", name, input.Path),
		Effects:  []toolpolicy.Effect{effect},
		Scope:    scope,
		ReadOnly: readOnly,
		RiskHint: workspaceRisk,
		Reason:   "workspace-contained file invocation",
		Target:   input.Path,
	}
	if scope != toolpolicy.ScopeWorkspace {
		assessment.Behavior = toolpolicy.BehaviorReviewable
		assessment.RiskHint = toolpolicy.RiskHigh
		assessment.Reason = "file target is outside the workspace"
	}
	return assessment, nil
}

func (t *BashTool) AssessPermission(ctx toolpolicy.Context, args json.RawMessage) (toolpolicy.Assessment, error) {
	var input bashArgs
	if err := json.Unmarshal(args, &input); err != nil {
		if t.restricted() {
			return toolpolicy.Assessment{Behavior: toolpolicy.BehaviorDeny, Action: "bash", Reason: "invalid shell arguments", RiskHint: toolpolicy.RiskHigh}, nil
		}
		return humanOnlyAssessment("bash", "invalid or missing shell command"), nil
	}
	if reason := t.commandRejection(input.Command); reason != "" {
		return toolpolicy.Assessment{Behavior: toolpolicy.BehaviorDeny, Action: "bash", Reason: reason, RiskHint: toolpolicy.RiskHigh}, nil
	}
	if strings.TrimSpace(input.Command) == "" {
		return humanOnlyAssessment("bash", "invalid or missing shell command"), nil
	}
	command := strings.TrimSpace(input.Command)
	workspace := firstPolicyValue(ctx.Workspace, t.workDir)
	cwd := firstPolicyValue(ctx.CWD, t.workDir, workspace)
	readOnly, risk, parsed := toolpolicy.AssessShell(command, workspace, cwd)
	if !parsed {
		return humanOnlyAssessment("bash "+command, "shell syntax could not be parsed"), nil
	}
	if t.readOnly && !readOnly {
		return humanOnlyAssessment("bash "+command, "command exceeds the read-only Bash capability ceiling"), nil
	}
	assessment := toolpolicy.Assessment{
		Behavior: toolpolicy.BehaviorReviewable,
		Action:   "bash " + command,
		Effects:  []toolpolicy.Effect{toolpolicy.EffectExecute},
		Scope:    toolpolicy.ScopeMixed,
		ReadOnly: readOnly,
		RiskHint: risk,
		Reason:   "shell invocation requires contextual review",
		Commands: []string{command},
	}
	if readOnly {
		assessment.Behavior = toolpolicy.BehaviorFastAllow
		assessment.Scope = toolpolicy.ScopeWorkspace
		assessment.Reason = "read-only workspace shell invocation"
	}
	return assessment, nil
}

func (t *AskUserQuestionTool) AssessPermission(toolpolicy.Context, json.RawMessage) (toolpolicy.Assessment, error) {
	return trustedSessionAssessment(t.Name(), toolpolicy.EffectInteract), nil
}

func (t *ReadTodoTool) AssessPermission(toolpolicy.Context, json.RawMessage) (toolpolicy.Assessment, error) {
	return trustedSessionAssessment(t.Name(), toolpolicy.EffectObserve), nil
}

func (t *UpdateTodoTool) AssessPermission(toolpolicy.Context, json.RawMessage) (toolpolicy.Assessment, error) {
	return trustedSessionAssessment(t.Name(), toolpolicy.EffectWorkflow), nil
}

func (t *SubmitPlanTool) AssessPermission(toolpolicy.Context, json.RawMessage) (toolpolicy.Assessment, error) {
	return trustedSessionAssessment(t.Name(), toolpolicy.EffectWorkflow), nil
}

func trustedSessionAssessment(action string, effect toolpolicy.Effect) toolpolicy.Assessment {
	return toolpolicy.Assessment{
		Behavior: toolpolicy.BehaviorFastAllow,
		Action:   action,
		Effects:  []toolpolicy.Effect{effect},
		Scope:    toolpolicy.ScopeWorkspace,
		ReadOnly: effect == toolpolicy.EffectObserve,
		RiskHint: toolpolicy.RiskLow,
		Reason:   "trusted session tool",
	}
}

func humanOnlyAssessment(action, reason string) toolpolicy.Assessment {
	return toolpolicy.Assessment{
		Behavior: toolpolicy.BehaviorHumanOnly,
		Action:   action,
		Effects:  []toolpolicy.Effect{toolpolicy.EffectUnknown},
		Scope:    toolpolicy.ScopeUnknown,
		RiskHint: toolpolicy.RiskHigh,
		Reason:   reason,
	}
}

func firstPolicyValue(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
