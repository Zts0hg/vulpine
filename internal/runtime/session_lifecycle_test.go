package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/Zts0hg/vulpine/internal/engine"
	"github.com/Zts0hg/vulpine/internal/session"
)

// TestServiceToolPairProjection checks both compaction inputs across interrupted and completed batches.
func TestServiceToolPairProjection(t *testing.T) {
	calls := make([]engine.ToolCall, 12)
	for i := range calls {
		calls[i] = engine.ToolCall{ID: fmt.Sprintf("call_%d", i), Name: "read_file"}
	}
	calls[0].ID = ""
	calls[1].ID = "svc_1_0"
	calls[2].ID = ""
	for _, saved := range []int{0, 1, 12} {
		raw := []session.MessageRecord{
			{Seq: 0, RunID: "a", Message: engine.Message{Role: engine.RoleUser, Content: "first"}},
			{Seq: 1, RunID: "a", Message: engine.Message{Role: engine.RoleAssistant, ToolCalls: calls}},
		}
		for i := range saved {
			raw = append(raw, session.MessageRecord{Seq: int64(2 + i), RunID: "a", Message: engine.Message{
				Role: engine.RoleUser, ToolCallID: calls[i].ID, Content: "saved"}})
		}
		raw = append(raw, session.MessageRecord{Seq: int64(len(raw)), RunID: "b", Message: engine.Message{Role: engine.RoleUser, Content: "continue"}})
		stored := cloneMessageRecords(raw)
		s := &AgentSession{record: session.StoredSession{Source: session.SOURCEService}, contextLoaded: true, contextRecords: raw}
		snapshot, state, err := s.contextSnapshot()
		if err != nil {
			t.Fatal(err)
		}
		view := projectStoredContext("system", &s.record, state, snapshot)
		if len(view) != 16 || view[15].Content != "continue" || view[15].ToolCallID != "" {
			t.Fatalf("saved=%d lost continuation", saved)
		}
		seen := map[string]bool{}
		for i, call := range view[2].ToolCalls {
			result := view[3+i]
			if call.ID == "" || seen[call.ID] || result.ToolCallID != call.ID || (calls[i].ID != "" && call.ID != calls[i].ID) {
				t.Errorf("saved=%d call %d id=%q result=%q", saved, i, call.ID, result.ToolCallID)
			}
			seen[call.ID] = true
			if i < saved && (snapshot[2+i].Message.ToolCallID != call.ID || result.Content != "saved" || result.IsError) {
				t.Errorf("saved result %d lost", i)
			}
			if i >= saved && (!result.IsError || !result.Untrusted) {
				t.Errorf("missing result %d looks successful", i)
			}
		}
		again, _, err := s.contextSnapshot()
		if err != nil || !reflect.DeepEqual(again, snapshot) || !reflect.DeepEqual(raw, stored) {
			t.Fatalf("projection changed history or IDs: %v", err)
		}
		s.record.Source = session.SOURCECLI
		ordinary, _, err := s.contextSnapshot()
		if err != nil || !reflect.DeepEqual(ordinary, stored) {
			t.Fatalf("ordinary session changed: %v", err)
		}
	}
}

// TestServiceMixedToolResults correlates ordered tool outputs without consuming a later prompt.
func TestServiceMixedToolResults(t *testing.T) {
	stored := &session.StoredSession{Source: session.SOURCEService}
	calls := []engine.ToolCall{{Name: "read_file"}, {ID: "q", Name: "ask_user_question"}, {Name: "read_file"}}
	batch := []session.MessageRecord{
		{Seq: 0, RunID: "one", Message: engine.Message{Role: engine.RoleAssistant, ToolCalls: calls}},
		{Seq: 1, RunID: "one", Message: engine.Message{Role: engine.RoleUser, Content: "read"}},
		{Seq: 2, RunID: "one", Message: engine.Message{Role: engine.RoleUser, ToolCallID: "q", Content: "answer"}},
		{Seq: 3, RunID: "one", Message: engine.Message{Role: engine.RoleUser, Content: ""}},
	}
	for saved := 0; saved <= len(calls); saved++ {
		records := append(cloneMessageRecords(batch[:1+saved]), session.MessageRecord{
			Seq: int64(1 + saved), RunID: "two", Message: engine.Message{Role: engine.RoleUser, Content: "next"}})
		got := projectStoredContext("sys", stored, nil, records)
		if len(got) != 6 || got[5].Content != "next" || got[5].Untrusted {
			t.Errorf("saved=%d: wrong batch or lost next prompt: %+v", saved, got)
			continue
		}
		for i, call := range calls {
			result := got[2+i]
			if result.ToolCallID != call.ID || (i < saved && (result.Content != batch[1+i].Message.Content || result.IsError)) ||
				(i >= saved && (!result.IsError || !result.Untrusted)) {
				t.Errorf("saved=%d: result %d: %+v", saved, i, result)
			}
		}
	}
}

// TestServiceInterruptedBatch keeps saved outcomes and closes only unanswered calls in model input.
func TestServiceInterruptedBatch(t *testing.T) {
	records := []session.MessageRecord{
		{Seq: 0, Message: engine.Message{Role: engine.RoleUser, Content: "earlier"}},
		{Seq: 1, Message: engine.Message{Role: engine.RoleAssistant, ToolCalls: []engine.ToolCall{{ID: "first"}, {ID: "second"}}}},
		{Seq: 2, Message: engine.Message{Role: engine.RoleUser, ToolCallID: "first", Content: "done"}},
		{Seq: 3, Message: engine.Message{Role: engine.RoleUser, Content: "continue"}},
		{Seq: 4, Message: engine.Message{Role: engine.RoleAssistant, ToolCalls: []engine.ToolCall{{ID: "second"}}}},
		{Seq: 5, Message: engine.Message{Role: engine.RoleUser, ToolCallID: "second", Content: "denied", IsError: true}},
	}
	original := cloneMessageRecords(records)
	state := &session.CompactState{Summary: "summary", CoveredUntilSeq: 0}
	stored := &session.StoredSession{Source: session.SOURCEService}
	for range 2 {
		got := projectStoredContext("system", stored, state, records)
		if len(got) != 8 || got[3].Content != "done" || got[4].ToolCallID != "second" || !got[4].IsError || !got[4].Untrusted ||
			got[5].Content != "continue" || got[7].Content != "denied" || !got[7].IsError {
			t.Fatalf("wrong projected results: %+v", got)
		}
	}
	if !reflect.DeepEqual(original, records) {
		t.Fatal("changed durable history")
	}
	state.CoveredUntilSeq = 2
	if got := projectStoredContext("system", stored, state, records); len(got) != 5 || got[2].Content != "continue" {
		t.Fatalf("resurrected covered tools: %+v", got)
	}
	stored.Source = session.SOURCECLI
	if got := projectStoredContext("system", stored, nil, records); len(got) != 7 || got[4].Content != "continue" {
		t.Fatalf("ordinary projection changed: %+v", got)
	}
}

/* TestSamePersistedValueCompactState checks JSON string replacement without losing sequence precision. */
func TestSamePersistedValueCompactState(t *testing.T) {
	saved := &session.CompactState{Summary: "中\ufffd\ufffd", CoveredUntilSeq: 1 << 53}
	live := *saved
	if !samePersistedValue(saved, &live) {
		t.Fatal("identical compact states differ")
	}
	live.Summary = "中\xe4\xb8"
	if !samePersistedValue(saved, &live) {
		t.Error("summary differs after JSON replaced the incomplete character")
	}
	live.CoveredUntilSeq++
	if samePersistedValue(saved, &live) {
		t.Error("changed sequence number accepted")
	}
	live = *saved
	live.Summary = `中\ufffd\ufffd`
	if samePersistedValue(saved, &live) {
		t.Error("literal backslash escapes mistaken for replacement characters")
	}
}

func TestRuntimeHarnessCreatesAndOpensProfileBoundSessions(t *testing.T) {
	store := newLifecycleStore()
	harness, err := NewRuntimeHarness(store)
	if err != nil {
		t.Fatal(err)
	}
	created, err := harness.CreateSession(context.Background(), TUIInteractive, SessionOptions{WorkDir: "/workspace"})
	if err != nil {
		t.Fatal(err)
	}
	if got := created.Snapshot(); got.ID != "session-1" || got.Profile != TUIInteractive || got.Source != session.SOURCECLI || got.WorkDir != "/workspace" {
		t.Fatalf("created session = %#v", got)
	}
	if _, err := harness.OpenSession(context.Background(), TUIInteractive, created.Snapshot().ID); !errors.Is(err, ErrSessionAlreadyOpen) {
		t.Fatalf("duplicate open = %v, want ErrSessionAlreadyOpen", err)
	}
	if _, err := harness.OpenSession(context.Background(), ChildRun, created.Snapshot().ID); err == nil {
		t.Fatal("child profile opened a CLI-source session")
	}
	if err := created.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	opened, err := harness.OpenSession(context.Background(), TUIInteractive, created.Snapshot().ID)
	if err != nil {
		t.Fatal(err)
	}
	if opened.Snapshot() != created.Snapshot() {
		t.Fatalf("opened session = %#v, want %#v", opened.Snapshot(), created.Snapshot())
	}
	if err := opened.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := NewRuntimeHarness(nil); err == nil {
		t.Fatal("nil session store accepted")
	}
}

func TestRuntimeHarnessRejectsInvalidStoresAndPreservesSessionMetadata(t *testing.T) {
	var typedNil *lifecycleStore
	if _, err := NewRuntimeHarness(typedNil); err == nil {
		t.Fatal("typed nil session store accepted")
	}

	store := newLifecycleStore()
	harness, _ := NewRuntimeHarness(store)
	options := SessionOptions{
		WorkDir: "/workspace", UserID: "user", ChatID: "chat",
		ParentSessionID: "parent-session", ParentRunID: "parent-run",
		DelegationID: "delegation", Agent: "reviewer",
	}
	agentSession, err := harness.CreateSession(context.Background(), ChildRun, options)
	if err != nil {
		t.Fatal(err)
	}
	gotOptions := store.createOptions()
	if gotOptions.Source != session.SOURCESubagent || gotOptions.WorkDir != options.WorkDir ||
		gotOptions.UserID != options.UserID || gotOptions.ChatID != options.ChatID ||
		gotOptions.ParentSessionID != options.ParentSessionID || gotOptions.ParentRunID != options.ParentRunID ||
		gotOptions.DelegationID != options.DelegationID || gotOptions.Agent != options.Agent {
		t.Fatalf("create options = %#v", gotOptions)
	}
	if got := agentSession.Snapshot(); got.ParentSessionID != options.ParentSessionID || got.ParentRunID != options.ParentRunID {
		t.Fatalf("session snapshot = %#v", got)
	}

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	createdBefore := store.sessionCount()
	if _, err := harness.CreateSession(cancelled, CLIExec, SessionOptions{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled create = %v", err)
	}
	if got := store.sessionCount(); got != createdBefore {
		t.Fatalf("cancelled create persisted %d sessions, want %d", got, createdBefore)
	}
}

func TestRuntimeHarnessRejectsMismatchedOpenedSessionIdentity(t *testing.T) {
	store := newLifecycleStore()
	harness, _ := NewRuntimeHarness(store)
	created, err := harness.CreateSession(context.Background(), CLIExec, SessionOptions{WorkDir: "/workspace"})
	if err != nil {
		t.Fatal(err)
	}
	id := created.Snapshot().ID
	if err := created.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	store.returnOpenID("another-session")
	if _, err := harness.OpenSession(context.Background(), CLIExec, id); err == nil {
		t.Fatal("store response with mismatched session identity accepted")
	}
}

func TestAgentSessionSerializesRunsWithContextAwareAdmission(t *testing.T) {
	store := newLifecycleStore()
	harness, _ := NewRuntimeHarness(store)
	agentSession, err := harness.CreateSession(context.Background(), CLIExec, SessionOptions{WorkDir: "/workspace"})
	if err != nil {
		t.Fatal(err)
	}
	first, err := agentSession.BeginRun(context.Background(), RunSpec{Prompt: "first", Model: "model-a"})
	if err != nil {
		t.Fatal(err)
	}

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := agentSession.BeginRun(cancelled, RunSpec{Prompt: "blocked"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("blocked run error = %v, want context cancellation", err)
	}
	if got := store.startCount(); got != 1 {
		t.Fatalf("start calls while blocked = %d, want 1", got)
	}
	if err := agentSession.FinishRun(first); err != nil {
		t.Fatal(err)
	}
	if err := agentSession.FinishRun(first); err != nil {
		t.Fatalf("idempotent finish = %v", err)
	}
	if got := store.finishCount(); got != 1 {
		t.Fatalf("finish calls = %d, want 1", got)
	}

	second, err := agentSession.BeginRun(context.Background(), RunSpec{Prompt: "second"})
	if err != nil {
		t.Fatal(err)
	}
	if second.Snapshot().RunID == first.Snapshot().RunID {
		t.Fatalf("run identity leaked: %#v / %#v", first.Snapshot(), second.Snapshot())
	}
	if err := agentSession.FinishRun(second); err != nil {
		t.Fatal(err)
	}
	if err := agentSession.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := agentSession.Close(context.Background()); err != nil {
		t.Fatalf("idempotent close = %v", err)
	}
	if _, err := agentSession.BeginRun(context.Background(), RunSpec{Prompt: "after close"}); !errors.Is(err, ErrSessionClosed) {
		t.Fatalf("run after close = %v, want ErrSessionClosed", err)
	}
}

func TestAgentSessionRejectsForeignAndMismatchedRunScopes(t *testing.T) {
	store := newLifecycleStore()
	harness, _ := NewRuntimeHarness(store)
	first, _ := harness.CreateSession(context.Background(), CLIExec, SessionOptions{WorkDir: "/one"})
	second, _ := harness.CreateSession(context.Background(), CLIExec, SessionOptions{WorkDir: "/two"})
	scope, err := first.BeginRun(context.Background(), RunSpec{Prompt: "first"})
	if err != nil {
		t.Fatal(err)
	}
	if err := second.FinishRun(scope); !errors.Is(err, ErrRunScopeOwner) {
		t.Fatalf("foreign finish = %v, want ErrRunScopeOwner", err)
	}
	if err := first.FinishRun(scope); err != nil {
		t.Fatal(err)
	}

	store.returnRunFor("wrong-session")
	if _, err := first.BeginRun(context.Background(), RunSpec{Prompt: "mismatched"}); err == nil {
		t.Fatal("mismatched stored run accepted")
	}
	next, err := first.BeginRun(context.Background(), RunSpec{Prompt: "after mismatch"})
	if err != nil {
		t.Fatalf("mismatched run leaked admission: %v", err)
	}
	_ = first.FinishRun(next)
}

func TestDistinctAgentSessionsHaveIndependentRunAdmission(t *testing.T) {
	store := newLifecycleStore()
	harness, _ := NewRuntimeHarness(store)
	first, _ := harness.CreateSession(context.Background(), CLIExec, SessionOptions{WorkDir: "/one"})
	second, _ := harness.CreateSession(context.Background(), CLIExec, SessionOptions{WorkDir: "/two"})
	firstScope, err := first.BeginRun(context.Background(), RunSpec{Prompt: "first"})
	if err != nil {
		t.Fatal(err)
	}
	secondScope, err := second.BeginRun(context.Background(), RunSpec{Prompt: "second"})
	if err != nil {
		t.Fatalf("distinct session blocked: %v", err)
	}
	if firstScope.Snapshot().SessionID == secondScope.Snapshot().SessionID {
		t.Fatal("distinct sessions share identity")
	}
	if err := first.FinishRun(firstScope); err != nil {
		t.Fatal(err)
	}
	if err := second.FinishRun(secondScope); err != nil {
		t.Fatal(err)
	}
}

func TestRunScopeFreezesRunOwnedValues(t *testing.T) {
	store := newLifecycleStore()
	harness, _ := NewRuntimeHarness(store)
	agentSession, _ := harness.CreateSession(context.Background(), ChildRun, SessionOptions{WorkDir: "/child"})
	turns := 9
	allowed := []string{"read_file", "bash"}
	observer := lifecycleObserver{}
	scope, err := agentSession.BeginRun(context.Background(), RunSpec{
		Prompt: "inspect", Model: "child-model", Effort: "high", MaxTurns: &turns,
		AllowedTools: allowed, DelegationDepth: intPointer(1), Observer: observer,
	})
	if err != nil {
		t.Fatal(err)
	}
	turns = 99
	allowed[0] = "write_file"
	got := scope.Snapshot()
	if got.Profile != ChildRun || got.SessionID != agentSession.Snapshot().ID || got.Model != "child-model" || got.Effort != "high" || got.MaxTurns != 9 || got.PermissionPolicy != "parent_ceiling" {
		t.Fatalf("run scope snapshot = %#v", got)
	}
	tools := scope.AllowedTools()
	tools[0] = "write_file"
	if want := []string{"bash", "read_file"}; !reflect.DeepEqual(scope.AllowedTools(), want) {
		t.Fatalf("scope tools = %v, want %v", scope.AllowedTools(), want)
	}
	if scope.Observer() != observer {
		t.Fatal("run observer was not frozen")
	}
	scope.Cancel()
	if !errors.Is(scope.Context().Err(), context.Canceled) {
		t.Fatalf("scope context = %v", scope.Context().Err())
	}
	if err := agentSession.FinishRun(scope); err != nil {
		t.Fatal(err)
	}
}

func TestRunStorageFailuresAreRetriableAndBlockSessionProgress(t *testing.T) {
	store := newLifecycleStore()
	harness, _ := NewRuntimeHarness(store)
	agentSession, _ := harness.CreateSession(context.Background(), CLIExec, SessionOptions{WorkDir: "/workspace"})
	store.failNextStart(errors.New("start failed"))
	if _, err := agentSession.BeginRun(context.Background(), RunSpec{Prompt: "first"}); err == nil {
		t.Fatal("start failure was lost")
	}
	scope, err := agentSession.BeginRun(context.Background(), RunSpec{Prompt: "second"})
	if err != nil {
		t.Fatalf("start failure leaked admission: %v", err)
	}
	store.failNextFinish(errors.New("finish failed"))
	if err := agentSession.FinishRun(scope); err == nil {
		t.Fatal("finish failure was lost")
	}
	if _, err := agentSession.BeginRun(context.Background(), RunSpec{Prompt: "blocked by recovery"}); !errors.Is(err, ErrSessionRecoveryRequired) {
		t.Fatalf("run after failed finish = %v, want ErrSessionRecoveryRequired", err)
	}
	if err := agentSession.Close(context.Background()); !errors.Is(err, ErrSessionRecoveryRequired) {
		t.Fatalf("close after failed finish = %v, want ErrSessionRecoveryRequired", err)
	}
	if err := agentSession.FinishRun(scope); err != nil {
		t.Fatalf("retry finish = %v", err)
	}
	next, err := agentSession.BeginRun(context.Background(), RunSpec{Prompt: "third"})
	if err != nil {
		t.Fatalf("finish failure leaked admission: %v", err)
	}
	_ = agentSession.FinishRun(next)
}

func TestFileStoreSatisfiesRuntimeSessionStoreAndPersistsRunMetadata(t *testing.T) {
	workDir := t.TempDir()
	fileStore := session.NewFileStoreWithHome(workDir, t.TempDir())
	var _ SessionStore = fileStore
	harness, err := NewRuntimeHarness(fileStore)
	if err != nil {
		t.Fatal(err)
	}
	agentSession, err := harness.CreateSession(context.Background(), CLIExec, SessionOptions{WorkDir: workDir})
	if err != nil {
		t.Fatal(err)
	}
	scope, err := agentSession.BeginRun(context.Background(), RunSpec{Prompt: "persist me"})
	if err != nil {
		t.Fatal(err)
	}
	if err := agentSession.FinishRun(scope); err != nil {
		t.Fatal(err)
	}
	runPath := filepath.Join(scope.Snapshot().RootDir, "run.json")
	contents, err := os.ReadFile(runPath)
	if err != nil {
		t.Fatal(err)
	}
	var storedRun session.StoredRun
	if err := json.Unmarshal(contents, &storedRun); err != nil {
		t.Fatal(err)
	}
	if storedRun.SessionID != agentSession.Snapshot().ID || storedRun.Prompt != "persist me" || storedRun.EndedAt == nil {
		t.Fatalf("stored run = %#v", storedRun)
	}
}

type lifecycleObserver struct{}

func (lifecycleObserver) ObserveRunFact(context.Context, RuntimeFact) {}

type lifecycleStore struct {
	mu             sync.Mutex
	sessions       map[session.ID]*session.StoredSession
	starts         int
	finishes       int
	startErr       error
	finishErr      error
	lastCreate     session.CreateOptions
	runSession     session.ID
	openID         session.ID
	compactLoadErr error
	compactSaveErr error
	messages       map[session.ID][]session.MessageRecord
	compact        map[session.ID]*session.CompactState
	messageErr     error
	loadErr        error
	messageTime    time.Time
}

func newLifecycleStore() *lifecycleStore {
	return &lifecycleStore{
		sessions: map[session.ID]*session.StoredSession{},
		messages: map[session.ID][]session.MessageRecord{}, compact: map[session.ID]*session.CompactState{},
	}
}

func (s *lifecycleStore) Create(options session.CreateOptions) (*session.StoredSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := session.ID(fmt.Sprintf("session-%d", len(s.sessions)+1))
	s.lastCreate = options
	stored := &session.StoredSession{
		ID: id, Source: options.Source, WorkDir: options.WorkDir, RootDir: "/sessions/" + string(id),
		UserID: options.UserID, ChatID: options.ChatID, ParentSessionID: options.ParentSessionID,
		ParentRunID: options.ParentRunID, DelegationID: options.DelegationID, Agent: options.Agent,
	}
	s.sessions[id] = stored
	copy := *stored
	return &copy, nil
}

func (s *lifecycleStore) Open(id session.ID) (*session.StoredSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	stored, ok := s.sessions[id]
	if !ok {
		return nil, session.ErrNotFound
	}
	copy := *stored
	if s.openID != "" {
		copy.ID = s.openID
		s.openID = ""
	}
	return &copy, nil
}

func (s *lifecycleStore) StartRun(storedSession *session.StoredSession, prompt string) (*session.StoredRun, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.startErr != nil {
		err := s.startErr
		s.startErr = nil
		return nil, err
	}
	s.starts++
	id := session.RunID(fmt.Sprintf("run-%d", s.starts))
	runSession := storedSession.ID
	if s.runSession != "" {
		runSession = s.runSession
		s.runSession = ""
	}
	return &session.StoredRun{ID: id, SessionID: runSession, RootDir: "/runs/" + string(id), Prompt: prompt}, nil
}

func (s *lifecycleStore) FinishRun(*session.StoredRun) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.finishes++
	if s.finishErr != nil {
		err := s.finishErr
		s.finishErr = nil
		return err
	}
	return nil
}

func (s *lifecycleStore) LoadMessageRecords(storedSession *session.StoredSession) ([]session.MessageRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.loadErr != nil {
		err := s.loadErr
		s.loadErr = nil
		return nil, err
	}
	return cloneMessageRecords(s.messages[storedSession.ID]), nil
}

func (s *lifecycleStore) AppendMessage(storedSession *session.StoredSession, runID session.RunID, message engine.Message, display string) (session.MessageRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.messageErr != nil {
		err := s.messageErr
		s.messageErr = nil
		return session.MessageRecord{}, err
	}
	records := s.messages[storedSession.ID]
	seq := int64(0)
	for _, record := range records {
		if record.Seq >= seq {
			seq = record.Seq + 1
		}
	}
	persisted := session.MessageRecord{
		Seq: seq, RunID: runID, Kind: session.MessageKindNormal,
		Time: s.messageTime, Message: cloneContextMessage(message), DisplayContent: display,
	}
	records = append(records, persisted)
	s.messages[storedSession.ID] = records
	return persisted, nil
}

func (s *lifecycleStore) LoadContextCompactState(storedSession *session.StoredSession) (*session.CompactState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.compactLoadErr != nil {
		err := s.compactLoadErr
		s.compactLoadErr = nil
		return nil, err
	}
	return cloneCompactState(s.compact[storedSession.ID]), nil
}

func (s *lifecycleStore) SaveContextCompactState(storedSession *session.StoredSession, state *session.CompactState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.compactSaveErr != nil {
		err := s.compactSaveErr
		s.compactSaveErr = nil
		return err
	}
	s.compact[storedSession.ID] = cloneCompactState(state)
	return nil
}

func (s *lifecycleStore) TruncateMessagesBefore(storedSession *session.StoredSession, seq int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	records := s.messages[storedSession.ID]
	kept := make([]session.MessageRecord, 0, len(records))
	for _, record := range records {
		if record.Seq < seq {
			kept = append(kept, record)
		}
	}
	s.messages[storedSession.ID] = kept
	return nil
}

func (s *lifecycleStore) startCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.starts
}

func (s *lifecycleStore) finishCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.finishes
}

func (s *lifecycleStore) failNextStart(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.startErr = err
}

func (s *lifecycleStore) failNextFinish(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.finishErr = err
}

func (s *lifecycleStore) createOptions() session.CreateOptions {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastCreate
}

func (s *lifecycleStore) sessionCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.sessions)
}

func (s *lifecycleStore) returnRunFor(id session.ID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.runSession = id
}

func (s *lifecycleStore) returnOpenID(id session.ID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.openID = id
}

func (s *lifecycleStore) messageRecords(id session.ID) []session.MessageRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneMessageRecords(s.messages[id])
}

func (s *lifecycleStore) seedMessages(id session.ID, records []session.MessageRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.messages[id] = cloneMessageRecords(records)
}

func (s *lifecycleStore) seedCompactState(id session.ID, state *session.CompactState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.compact[id] = cloneCompactState(state)
}

func (s *lifecycleStore) compactState(id session.ID) *session.CompactState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneCompactState(s.compact[id])
}

func (s *lifecycleStore) failNextCompactLoad(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.compactLoadErr = err
}

func (s *lifecycleStore) failNextCompactSave(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.compactSaveErr = err
}

func (s *lifecycleStore) failNextMessage(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.messageErr = err
}

func (s *lifecycleStore) failNextLoad(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loadErr = err
}

func intPointer(value int) *int { return &value }
