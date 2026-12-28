package runtime

import (
	"reflect"
	"testing"
	"time"

	"github.com/Zts0hg/vulpine/internal/session"
)

func TestProfilesResolveToConfirmedFlatSnapshots(t *testing.T) {
	tests := []struct {
		name ProfileName
		want ProfileSnapshot
	}{
		{TUIInteractive, ProfileSnapshot{Name: TUIInteractive, SessionLifecycle: "selectable_multi_run", SessionSource: session.SOURCECLI, ExplicitSession: true, ContinueLatest: true, ForceNewSession: true, WorkspaceScope: "launch_fixed", ModelScope: "mutable_future_runs", ContextBudgetPolicy: "selected_model", ModelStreaming: true, ModelDeltaObservation: true, DefaultMaxTurns: 0, TurnLimitMutable: true, Scheduling: "session_serial", ToolCeiling: "ask_user_question,bash,delegate_task,edit_file,read_file,read_todo,skill,update_todo,write_file", QuestionPort: "interactive", PlanReview: true, PermissionPolicy: "interactive", DefaultThinking: false, ThinkingMutable: true, MemoryPolicy: "session_automemory_async", Checkpoint: true, Rewind: true, CompactionPolicy: "automatic_and_manual", ExtractionPolicy: "asynchronous", ObservationPolicy: "ordered_lifecycle_and_deltas", MaxDelegationDepth: 1}},
		{CLIExec, ProfileSnapshot{Name: CLIExec, SessionLifecycle: "selectable_single_run", SessionSource: session.SOURCECLI, ExplicitSession: true, ContinueLatest: true, ForceNewSession: true, WorkspaceScope: "invocation_fixed", ModelScope: "run_fixed", ContextBudgetPolicy: "selected_model", ModelStreaming: true, DefaultMaxTurns: 0, TurnLimitMutable: true, Scheduling: "synchronous_once", ToolCeiling: "bash,delegate_task,edit_file,read_file,read_todo,skill,update_todo,write_file", PermissionPolicy: "none", DefaultThinking: false, ThinkingMutable: true, MemoryPolicy: "session_automemory_drained", Checkpoint: true, CompactionPolicy: "automatic", ExtractionPolicy: "tracked_and_drained", ObservationPolicy: "final_only", MaxDelegationDepth: 1}},
		{BenchmarkEval, ProfileSnapshot{Name: BenchmarkEval, SessionLifecycle: "fresh_per_repeat", SessionSource: session.SOURCECLI, WorkspaceScope: "fresh_fixture_copy", ModelScope: "settings_resolved", ContextBudgetPolicy: "case_model", DefaultMaxTurns: 12, TurnLimitMutable: true, DefaultTaskTimeout: 10 * time.Minute, TaskTimeoutMutable: true, Scheduling: "serial_repeats", ToolCeiling: "bash,edit_file,read_file,read_todo,update_todo,write_file", PermissionPolicy: "none", MemoryPolicy: "session_only", CompactionPolicy: "automatic", ExtractionPolicy: "none", ObservationPolicy: "structured_evaluation", MaxDelegationDepth: 0}},
		{ChildRun, ProfileSnapshot{Name: ChildRun, SessionLifecycle: "fresh_child", SessionSource: session.SOURCESubagent, WorkspaceScope: "parent_inherited", ModelScope: "parent_inherited", ContextBudgetPolicy: "parent_model_snapshot", DefaultMaxTurns: 200, MaxTurnsCeiling: 200, TurnLimitMutable: true, Scheduling: "parent_waits", ToolCeiling: "bash,edit_file,read_file,write_file", PermissionPolicy: "parent_ceiling", DefaultReadOnly: true, ReadOnlyMutable: true, MemoryPolicy: "isolated_session_shared_readonly_automemory", CompactionPolicy: "automatic", ExtractionPolicy: "none", ObservationPolicy: "typed_parent_report", DefaultDelegationDepth: 1, MaxDelegationDepth: 1}},
		{AutodevPipeline, ProfileSnapshot{Name: AutodevPipeline, SessionLifecycle: "fresh_per_item_attempt", SessionSource: session.SOURCECLI, WorkspaceScope: "item_worktree", ModelScope: "config_override", ContextBudgetPolicy: "item_model", DefaultMaxTurns: 0, TurnLimitMutable: true, Scheduling: "serial_items", ToolCeiling: "AskUserQuestion,ask_user_question,bash,delegate_task,edit_file,read_file,read_todo,skill,update_todo,write_file", QuestionPort: "engineer", PermissionPolicy: "full_access_no_human", MemoryPolicy: "session_automemory_async", Checkpoint: true, CompactionPolicy: "automatic", ExtractionPolicy: "item_owned_drain_close", ObservationPolicy: "typed_core_outcome", MaxDelegationDepth: 1}},
	}

	for _, test := range tests {
		t.Run(string(test.name), func(t *testing.T) {
			profile, err := ResolveProfile(test.name)
			if err != nil {
				t.Fatal(err)
			}
			if got := profile.Snapshot(); got != test.want {
				t.Fatalf("profile snapshot = %#v, want %#v", got, test.want)
			}
		})
	}

	if names := ProfileNames(); !reflect.DeepEqual(names, []ProfileName{TUIInteractive, CLIExec, BenchmarkEval, ChildRun, AutodevPipeline, Embedded, Service}) {
		t.Fatalf("profile names = %v", names)
	}
	for _, name := range []ProfileName{"unknown", "FeishuRemote", "AgentOpsTask"} {
		if _, err := ResolveProfile(name); err == nil {
			t.Errorf("unexpected profile %q resolved", name)
		}
	}
	for _, name := range ProfileNames() {
		snapshot := mustProfile(t, name).Snapshot()
		if snapshot.ContextBudgetPolicy == "" {
			t.Errorf("%s has no context-budget policy", name)
		}
		if snapshot.ModelDeltaObservation && !snapshot.ModelStreaming {
			t.Errorf("%s observes model deltas without streaming", name)
		}
	}
}

/* TestServiceSessionPolicy keeps scheduling in the service and state in the session. */
func TestServiceSessionPolicy(t *testing.T) {
	p := mustProfile(t, Service)
	s := p.Snapshot()
	if s.DefaultTaskTimeout != 0 || s.ExtractionPolicy != "none" || s.MemoryPolicy != "session_only" || s.MaxDelegationDepth != 1 || s.CompactionPolicy != "automatic" || s.SessionSource != "service" {
		t.Fatalf("unexpected service policy: %+v", s)
	}
	for _, turns := range []int{0, 1, 401} {
		r, err := p.Resolve(RunSpec{MaxTurns: &turns})
		if err != nil || r.Snapshot().MaxTurns != turns || r.Snapshot().TaskTimeout != 0 {
			t.Fatalf("turns=%d resolved=%+v error=%v", turns, r.Snapshot(), err)
		}
	}
	timeout := time.Minute
	if _, err := p.Resolve(RunSpec{TaskTimeout: &timeout}); err == nil {
		t.Fatal("a wall timer overrides the scheduler's human-wait exclusion")
	}
}

func TestProfileSnapshotIsFlatAndContainsNoPerRunValues(t *testing.T) {
	typeOf := reflect.TypeOf(ProfileSnapshot{})
	forbidden := map[string]bool{
		"Prompt": true, "DisplayPrompt": true, "UntrustedPrompt": true, "SessionID": true, "CollaborationMode": true,
		"ProviderProtocol": true, "Model": true, "Effort": true, "WorkDir": true,
		"LogDir": true, "Task": true, "BenchmarkCase": true, "ParentSessionID": true,
		"Observer": true, "AllowedTools": true,
	}
	for index := 0; index < typeOf.NumField(); index++ {
		field := typeOf.Field(index)
		if forbidden[field.Name] {
			t.Errorf("ProfileSnapshot owns per-run field %s", field.Name)
		}
		switch field.Type.Kind() {
		case reflect.Array, reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice, reflect.Struct:
			t.Errorf("ProfileSnapshot.%s is not a flat immutable value: %s", field.Name, field.Type)
		}
	}

	names := ProfileNames()
	names[0] = ProfileName("mutated")
	if ProfileNames()[0] != TUIInteractive {
		t.Fatal("caller mutated the stable profile-name catalog")
	}
}

func TestRunSpecResolvesImmutableNarrowedToolSnapshot(t *testing.T) {
	profile, err := ResolveProfile(TUIInteractive)
	if err != nil {
		t.Fatal(err)
	}
	allowed := []string{"read_file", "bash", "read_file"}
	resolved, err := profile.Resolve(RunSpec{Prompt: "inspect", AllowedTools: allowed})
	if err != nil {
		t.Fatal(err)
	}
	allowed[0] = "write_file"
	if got, want := resolved.Snapshot().AllowedTools, "bash,read_file"; got != want {
		t.Fatalf("resolved tools = %q, want %q", got, want)
	}
	tools := resolved.AllowedTools()
	tools[0] = "write_file"
	if got, want := resolved.AllowedTools(), []string{"bash", "read_file"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("caller mutated resolved tool snapshot: %v", got)
	}

	intersected, err := profile.Resolve(RunSpec{AllowedTools: []string{"read_file", "not-in-profile"}})
	if err != nil || intersected.Snapshot().AllowedTools != "read_file" {
		t.Fatalf("ceiling intersection = %#v, %v", intersected.Snapshot(), err)
	}
	denyAll, err := profile.Resolve(RunSpec{AllowedTools: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	if denyAll.Snapshot().AllowedTools != "" {
		t.Fatalf("explicit empty tools snapshot = %q, want empty string", denyAll.Snapshot().AllowedTools)
	}
	if tools := denyAll.AllowedTools(); tools == nil || len(tools) != 0 {
		t.Fatalf("explicit empty tools = %#v, want non-nil empty slice", tools)
	}
	if _, err := profile.Resolve(RunSpec{ReadOnly: boolValue(true)}); err == nil {
		t.Fatal("TUI accepted unsupported read-only variation")
	}
}

func TestRunSpecCannotRelaxBudgetThinkingOrDelegationCeilings(t *testing.T) {
	child := mustProfile(t, ChildRun)
	resolved, err := child.Resolve(RunSpec{MaxTurns: intValue(10), ReadOnly: boolValue(true), AllowedTools: []string{"read_file", "bash"}, DelegationDepth: intValue(1)})
	if err != nil {
		t.Fatal(err)
	}
	if got := resolved.Snapshot().MaxTurns; got != 10 {
		t.Fatalf("child narrowed turns = %d, want 10", got)
	}
	if got, want := resolved.Snapshot().AllowedTools, "bash,read_file"; got != want {
		t.Fatalf("read-only child tools = %q, want %q", got, want)
	}
	empty, err := child.Resolve(RunSpec{ReadOnly: boolValue(true), AllowedTools: []string{"write_file"}})
	if err != nil || empty.Snapshot().AllowedTools != "" {
		t.Fatalf("read-only intersection = %#v, %v", empty.Snapshot(), err)
	}
	for _, spec := range []RunSpec{
		{DelegationDepth: intValue(2)},
		{Thinking: boolValue(true)},
		{MaxTurns: intValue(201)},
		{MaxTurns: intValue(0)},
	} {
		if _, err := child.Resolve(spec); err == nil {
			t.Fatalf("child ceiling expanded by %#v", spec)
		}
	}
}

func TestRunSpecValidationRejectsContradictoryDynamicInput(t *testing.T) {
	profile := mustProfile(t, CLIExec)
	for _, spec := range []RunSpec{
		{SessionID: "existing", ForceNewSession: true},
		{SessionID: "existing", ContinueLatest: true},
		{ForceNewSession: true, ContinueLatest: true},
		{DelegationDepth: intValue(-1)},
	} {
		if _, err := profile.Resolve(spec); err == nil {
			t.Fatalf("contradictory run spec accepted: %#v", spec)
		}
	}
}

func TestSessionSelectionRespectsPerProfileCeilings(t *testing.T) {
	for _, name := range []ProfileName{BenchmarkEval, ChildRun, AutodevPipeline} {
		profile := mustProfile(t, name)
		for _, spec := range []RunSpec{{ForceNewSession: true}, {SessionID: "existing"}, {ContinueLatest: true}} {
			if _, err := profile.Resolve(spec); err == nil {
				t.Fatalf("%s accepted caller-controlled session selection: %+v", name, spec)
			}
		}
	}
}

func TestTaskTimeoutResolvesOnlyForProfilePermittedVariation(t *testing.T) {
	benchmark := mustProfile(t, BenchmarkEval)
	if got, err := benchmark.Resolve(RunSpec{}); err != nil || got.Snapshot().TaskTimeout != 10*time.Minute {
		t.Fatalf("benchmark default timeout = %v, %v", got.Snapshot().TaskTimeout, err)
	}
	if got, err := benchmark.Resolve(RunSpec{TaskTimeout: durationValue(30 * time.Second)}); err != nil || got.Snapshot().TaskTimeout != 30*time.Second {
		t.Fatalf("benchmark case timeout = %v, %v", got.Snapshot().TaskTimeout, err)
	}
	if _, err := benchmark.Resolve(RunSpec{TaskTimeout: durationValue(0)}); err == nil {
		t.Fatal("benchmark accepted non-positive case timeout")
	}
	if _, err := mustProfile(t, CLIExec).Resolve(RunSpec{TaskTimeout: durationValue(time.Minute)}); err == nil {
		t.Fatal("CLI accepted a task timeout override")
	}
}

func mustProfile(t *testing.T, name ProfileName) Profile {
	t.Helper()
	profile, err := ResolveProfile(name)
	if err != nil {
		t.Fatal(err)
	}
	return profile
}

func intValue(value int) *int { return &value }

func boolValue(value bool) *bool { return &value }

func durationValue(value time.Duration) *time.Duration { return &value }
