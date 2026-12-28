package slash

import (
	"context"
	"log"
	"os/exec"
	"time"
)

// DefaultHookTimeout caps a single hook's runtime when the caller passes
// timeout <= 0. Hooks are intended to be short, side-effecting commands;
// any genuine long-running work belongs in the command body, not a hook.
const DefaultHookTimeout = 30 * time.Second

// ExecuteHooks runs the `before` hook from h, if defined. Failures are
// logged but never returned — hooks must not block command execution.
func ExecuteHooks(ctx context.Context, h *FrontmatterHooks, workDir string, timeout time.Duration) error {
	if h == nil || h.Before == "" {
		return nil
	}
	runHook(ctx, "before", h.Before, workDir, timeout, nil)
	return nil
}

// ExecuteAfterHook runs the `after` hook from h, if defined. Failures are
// logged but never returned.
func ExecuteAfterHook(ctx context.Context, h *FrontmatterHooks, workDir string, timeout time.Duration) error {
	if h == nil || h.After == "" {
		return nil
	}
	runHook(ctx, "after", h.After, workDir, timeout, nil)
	return nil
}

func runHook(ctx context.Context, phase, command, workDir string, timeout time.Duration, managed ManagedShell) {
	if command == "" {
		return
	}
	if timeout <= 0 {
		timeout = DefaultHookTimeout
	}
	hookCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var err error
	if managed != nil {
		err = managed(hookCtx, workDir, command, nil)
	} else {
		cmd := exec.CommandContext(hookCtx, "sh", "-c", command)
		configureEmbeddedShellCommand(cmd)
		cmd.Dir = workDir
		err = cmd.Run()
	}
	if err != nil {
		if observer := hookObserver(ctx); observer != nil {
			observer(HookDiagnostic{Phase: phase, Err: err})
		}
		log.Printf("[slash] %s hook failed (non-blocking): %v", phase, err)
	}
}
