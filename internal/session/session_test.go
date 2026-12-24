package session

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zts0hg/vulpine/internal/schema"
)

func TestSessionRunAndMessageLog(t *testing.T) {
	workDir := t.TempDir()
	store := NewFileStoreWithHome(workDir, t.TempDir())

	sess, err := store.Create(CreateOptions{
		Source:  SOURCECLI,
		WorkDir: workDir,
		UserID:  "u1",
		ChatID:  "c1",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if _, err := os.Stat(sess.MessagesPath()); err != nil {
		t.Fatalf("messages log was not created: %v", err)
	}

	run, err := store.StartRun(sess, "inspect bug")
	if err != nil {
		t.Fatalf("StartRun() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(run.RootDir, "run.json")); err != nil {
		t.Fatalf("run metadata was not created: %v", err)
	}
	if err := store.FinishRun(run); err != nil {
		t.Fatalf("FinishRun() error = %v", err)
	}

	log := NewMessageLog(sess)
	if _, err := log.Append(run.ID, schema.Message{Role: schema.RoleUser, Content: "first"}); err != nil {
		t.Fatalf("Append(user) error = %v", err)
	}
	if _, err := log.Append(run.ID, schema.Message{Role: schema.RoleAssistant, Content: "second"}); err != nil {
		t.Fatalf("Append(assistant) error = %v", err)
	}

	messages, err := log.LoadMessages()
	if err != nil {
		t.Fatalf("LoadMessages() error = %v", err)
	}
	if len(messages) != 2 {
		t.Fatalf("LoadMessages() len = %d, want 2", len(messages))
	}
	if messages[0].Content != "first" || messages[1].Content != "second" {
		t.Fatalf("messages are not chronological: %#v", messages)
	}
}

func TestFileStoreCreateLeavesWorkingMemoryToRuntimeInitializer(t *testing.T) {
	workDir := t.TempDir()
	store := NewFileStoreWithHome(workDir, t.TempDir())
	storedSession, err := store.Create(CreateOptions{Source: SOURCECLI, WorkDir: workDir})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	memoryPath := filepath.Join(storedSession.RootDir, "working_memory.md")
	if _, err := os.Stat(memoryPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Stat(working_memory.md) error = %v, want os.ErrNotExist", err)
	}
}

/* TestServiceHistoryLargeRecords checks restart, sequence recovery and local history display. */
func TestServiceHistoryLargeRecords(t *testing.T) {
	for _, tc := range []struct {
		name string
		char string
		size int
	}{
		{"plain", "x", 11 << 20},
		{"JSON escaping", "&", 2 << 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			workDir, storage := t.TempDir(), t.TempDir()
			store := NewServiceStore(workDir, storage)
			s, err := store.Create(CreateOptions{Source: SOURCEService})
			if err != nil {
				t.Fatal(err)
			}
			msg := schema.Message{Role: schema.RoleUser, Content: strings.Repeat(tc.char, tc.size)}
			if _, err := store.AppendMessage(s, "remote", msg, "original prompt"); err != nil {
				t.Fatal(err)
			}
			ordinary := NewMessageLog(&StoredSession{RootDir: s.RootDir, Source: SOURCECLI})
			if _, err := ordinary.LoadRecords(); err == nil {
				t.Fatal("ordinary sessions no longer enforce the 10 MiB record limit")
			}

			store = NewServiceStore(workDir, storage)
			id, err := store.ServiceID()
			if err != nil || id != s.ID {
				t.Fatalf("ServiceID() = %q, %v, want %q", id, err, s.ID)
			}
			reopened, err := store.Open(id)
			if err != nil {
				t.Fatal(err)
			}
			next, err := store.AppendMessage(reopened, "local", schema.Message{Role: schema.RoleAssistant, Content: "reply"}, "")
			if err != nil || next.Seq != 1 {
				t.Fatalf("append after restart seq = %d, err = %v", next.Seq, err)
			}
			history, err := store.LoadMessageRecords(reopened)
			if err != nil || len(history) != 2 {
				t.Fatalf("reopening history returned %d records, err = %v", len(history), err)
			}
			if history[0].Message.Content != msg.Content || history[0].HumanContent() != "original prompt" || history[1].Message.Content != "reply" {
				t.Fatal("history did not preserve model and display content in order")
			}
		})
	}
}

/* TestServiceHistoryCheckpoint checks recovery before and after the first committed record. */
func TestServiceHistoryCheckpoint(t *testing.T) {
	work, storage := t.TempDir(), t.TempDir()
	store := NewServiceStore(work, storage)
	s, err := store.Create(CreateOptions{Source: SOURCEService})
	if err != nil {
		t.Fatal(err)
	}
	assertRestart := func(ok bool) {
		t.Helper()
		id, err := NewServiceStore(work, storage).ServiceID()
		if (err == nil) != ok || ok && id != s.ID {
			t.Fatalf("restart expected valid=%v, got %q, %v", ok, id, err)
		}
	}
	assertRestart(true)
	msg := schema.Message{Role: schema.RoleUser, Content: "first"}
	if _, err := store.AppendMessage(s, "r", msg, ""); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(s.RootDir, "history.json")
	saved, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	assertRestart(false)
	if _, err := store.AppendMessage(s, "r", msg, ""); err == nil {
		t.Fatal("append replaced missing checkpoint")
	}
	if err := os.WriteFile(marker, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	assertRestart(false)
	if err := os.WriteFile(marker, saved, 0600); err != nil {
		t.Fatal(err)
	}
	assertRestart(true)
	// A crash can leave the final complete record on disk before the checkpoint advances.
	if _, err := store.AppendMessage(s, "r", schema.Message{Role: schema.RoleAssistant, Content: "reply"}, ""); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(marker, saved, 0600); err != nil {
		t.Fatal(err)
	}
	assertRestart(true)
	if next, err := store.AppendMessage(s, "r2", msg, ""); err != nil || next.Seq != 2 {
		t.Fatal("failed to preserve the complete tail", next.Seq, err)
	}
	if err := store.TruncateMessagesBefore(s, 1); err != nil {
		t.Fatal(err)
	}
	assertRestart(true)
	if err := os.Truncate(s.MessagesPath(), 0); err != nil {
		t.Fatal(err)
	}
	assertRestart(false)
}

/* TestServiceHistoryLineEndings verifies that every accepted log can take another record. */
func TestServiceHistoryLineEndings(t *testing.T) {
	const first = `{"seq":0,"run_id":"remote","message":{"role":"user","content":"first"}}`
	reply := schema.Message{Role: schema.RoleAssistant, Content: "second"}
	for _, tc := range []struct {
		name, data string
		count      int
	}{
		{"empty", "", 0},
		{"LF", first + "\n", 1},
		{"CRLF", first + "\r\n", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &StoredSession{RootDir: t.TempDir(), Source: SOURCEService}
			if err := os.WriteFile(s.MessagesPath(), []byte(tc.data), 0600); err != nil {
				t.Fatal(err)
			}
			log := NewMessageLog(s)
			if seq, err := log.Append("local", reply); err != nil || seq != int64(tc.count) {
				t.Fatalf("append seq=%d, err=%v", seq, err)
			}
			if records, err := log.LoadRecords(); err != nil || len(records) != tc.count+1 || records[tc.count].Message.Content != reply.Content {
				t.Fatalf("history=%+v, err=%v", records, err)
			}
		})
	}
	for _, cached := range []bool{false, true} {
		name := "reopened"
		if cached {
			name = "cached sequence"
		}
		t.Run(name, func(t *testing.T) {
			s := &StoredSession{RootDir: t.TempDir(), Source: SOURCEService}
			write := func(content string) {
				t.Helper()
				if err := os.WriteFile(s.MessagesPath(), []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
			}
			log := NewMessageLog(s)
			if cached {
				write(first + "\n")
				if seq, err := log.NextSeq(); err != nil || seq != 1 {
					t.Fatalf("initial sequence=%d, err=%v", seq, err)
				}
			}
			write(first)
			cli := NewMessageLog(&StoredSession{RootDir: s.RootDir, Source: SOURCECLI})
			if records, err := cli.LoadRecords(); err != nil || len(records) != 1 || records[0].Message.Content != "first" {
				t.Fatalf("ordinary history=%+v, err=%v", records, err)
			}
			if records, err := log.LoadRecords(); err == nil || records != nil {
				t.Error("service accepted an unterminated final record")
			}
			if _, err := log.NextSeq(); err == nil {
				t.Error("assigned a sequence without a final newline")
			}
			if _, err := log.Append("local", reply); err == nil {
				t.Error("appended to an unterminated record")
			}
			if data, err := os.ReadFile(s.MessagesPath()); err != nil || string(data) != first {
				t.Fatalf("history after rejected append=%q, err=%v", data, err)
			}
			write(first + "\n")
			if seq, err := log.Append("local", reply); err != nil || seq != 1 {
				t.Fatalf("append after restore seq=%d, err=%v", seq, err)
			}
			if records, err := log.LoadRecords(); err != nil || len(records) != 2 || records[0].Message.Content != "first" || records[1].Message.Content != reply.Content {
				t.Fatalf("restored history=%+v, err=%v", records, err)
			}
		})
	}
}

/* TestMessageLogRejectsMalformedLines keeps the one-record-per-line contract on reload. */
func TestMessageLogRejectsMalformedLines(t *testing.T) {
	s := &StoredSession{RootDir: t.TempDir(), Source: SOURCEService}
	for _, line := range []string{"{", "{}{}\n", "{\n}\n"} {
		if err := os.WriteFile(s.MessagesPath(), []byte("{}\n"+line), 0600); err != nil {
			t.Fatal(err)
		}
		log := NewMessageLog(s)
		if records, err := log.LoadRecords(); err == nil || records != nil {
			t.Errorf("accepted history containing %q", line)
		}
		if _, err := log.NextSeq(); err == nil {
			t.Errorf("assigned a sequence after malformed record %q", line)
		}
	}
}

func TestMessageLogNormalizesEmptyToolCallArguments(t *testing.T) {
	workDir := t.TempDir()
	store := NewFileStoreWithHome(workDir, t.TempDir())

	sess, err := store.Create(CreateOptions{
		Source:  SOURCECLI,
		WorkDir: workDir,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	run, err := store.StartRun(sess, "inspect")
	if err != nil {
		t.Fatalf("StartRun() error = %v", err)
	}

	log := NewMessageLog(sess)
	_, err = log.Append(run.ID, schema.Message{
		Role: schema.RoleAssistant,
		ToolCalls: []schema.ToolCall{{
			ID:        "call-1",
			Name:      "read_file",
			Arguments: json.RawMessage{},
		}},
	})
	if err != nil {
		t.Fatalf("Append() error = %v", err)
	}

	messages, err := log.LoadMessages()
	if err != nil {
		t.Fatalf("LoadMessages() error = %v", err)
	}
	if got := string(messages[0].ToolCalls[0].Arguments); got != "{}" {
		t.Fatalf("stored arguments = %q, want {}", got)
	}
}

func TestMessageLogAppendReturnsSeq(t *testing.T) {
	workDir := t.TempDir()
	store := NewFileStoreWithHome(workDir, t.TempDir())
	sess, err := store.Create(CreateOptions{
		Source:  SOURCECLI,
		WorkDir: workDir,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	log := NewMessageLog(sess)
	first, err := log.Append("run-1", schema.Message{Role: schema.RoleUser, Content: "first"})
	if err != nil {
		t.Fatalf("Append(first) error = %v", err)
	}
	second, err := log.Append("run-1", schema.Message{Role: schema.RoleAssistant, Content: "second"})
	if err != nil {
		t.Fatalf("Append(second) error = %v", err)
	}
	if first != 0 || second != 1 {
		t.Fatalf("seqs = %d, %d; want 0, 1", first, second)
	}
}

func TestMessageLogLoadMessagesForRunFiltersByRunID(t *testing.T) {
	workDir := t.TempDir()
	store := NewFileStoreWithHome(workDir, t.TempDir())
	sess, err := store.Create(CreateOptions{
		Source:  SOURCECLI,
		WorkDir: workDir,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	log := NewMessageLog(sess)
	// Two runs with interleaved seqs. LoadMessagesForRun must return only the
	// requested run's messages regardless of when it reads the log (timing-
	// independent), so a delayed post-run consumer cannot pick up a later run.
	if _, err := log.Append("run-1", schema.Message{Role: schema.RoleUser, Content: "run1-q"}); err != nil {
		t.Fatalf("Append(run1-q) error = %v", err)
	}
	if _, err := log.Append("run-1", schema.Message{Role: schema.RoleAssistant, Content: "run1-a"}); err != nil {
		t.Fatalf("Append(run1-a) error = %v", err)
	}
	if _, err := log.Append("run-2", schema.Message{Role: schema.RoleUser, Content: "run2-q"}); err != nil {
		t.Fatalf("Append(run2-q) error = %v", err)
	}
	if _, err := log.Append("run-2", schema.Message{Role: schema.RoleAssistant, Content: "run2-a"}); err != nil {
		t.Fatalf("Append(run2-a) error = %v", err)
	}

	run2, err := log.LoadMessagesForRun("run-2")
	if err != nil {
		t.Fatalf("LoadMessagesForRun(run-2) error = %v", err)
	}
	if len(run2) != 2 || run2[0].Content != "run2-q" || run2[1].Content != "run2-a" {
		t.Fatalf("LoadMessagesForRun(run-2) = %#v, want only run-2 messages", run2)
	}

	run1, err := log.LoadMessagesForRun("run-1")
	if err != nil {
		t.Fatalf("LoadMessagesForRun(run-1) error = %v", err)
	}
	if len(run1) != 2 || run1[0].Content != "run1-q" {
		t.Fatalf("LoadMessagesForRun(run-1) = %#v, want only run-1 messages", run1)
	}

	none, err := log.LoadMessagesForRun("run-3")
	if err != nil {
		t.Fatalf("LoadMessagesForRun(run-3) error = %v", err)
	}
	if len(none) != 0 {
		t.Fatalf("LoadMessagesForRun(unknown) = %#v, want empty", none)
	}
}

func TestMessageLogTruncateBeforeSeq(t *testing.T) {
	workDir := t.TempDir()
	store := NewFileStoreWithHome(workDir, t.TempDir())
	sess, err := store.Create(CreateOptions{
		Source:  SOURCECLI,
		WorkDir: workDir,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	log := NewMessageLog(sess)
	if _, err := log.Append("run-1", schema.Message{Role: schema.RoleUser, Content: "first"}); err != nil {
		t.Fatalf("Append(first) error = %v", err)
	}
	if _, err := log.Append("run-1", schema.Message{Role: schema.RoleAssistant, Content: "answer"}); err != nil {
		t.Fatalf("Append(answer) error = %v", err)
	}
	if _, err := log.Append("run-2", schema.Message{Role: schema.RoleUser, Content: "retry me"}); err != nil {
		t.Fatalf("Append(retry) error = %v", err)
	}
	if err := log.TruncateBeforeSeq(2); err != nil {
		t.Fatalf("TruncateBeforeSeq() error = %v", err)
	}
	records, err := log.LoadRecords()
	if err != nil {
		t.Fatalf("LoadRecords() error = %v", err)
	}
	if len(records) != 2 || records[1].Message.Content != "answer" {
		t.Fatalf("records after truncate = %#v", records)
	}
	next, err := log.Append("run-3", schema.Message{Role: schema.RoleUser, Content: "new"})
	if err != nil {
		t.Fatalf("Append(new) error = %v", err)
	}
	if next != 2 {
		t.Fatalf("next seq = %d, want reused 2", next)
	}
}

func TestFileStoreStoresSessionsUnderHomeProjectDirectory(t *testing.T) {
	workDir := t.TempDir()
	homeDir := t.TempDir()
	store := NewFileStoreWithHome(workDir, homeDir)

	sess, err := store.Create(CreateOptions{
		Source:  SOURCECLI,
		WorkDir: workDir,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	projectKey := encodeProjectPath(cleanAbsPath(workDir))
	wantBase := filepath.Join(homeDir, ".vulpine", "projects", projectKey, "sessions")
	if got := filepath.Dir(sess.RootDir); got != wantBase {
		t.Fatalf("session parent dir = %q, want %q", got, wantBase)
	}
	if _, err := os.Stat(filepath.Join(sess.RootDir, "session.json")); err != nil {
		t.Fatalf("session metadata was not created under home project dir: %v", err)
	}
	if _, err := os.Stat(filepath.Join(workDir, ".vulpine")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Create() wrote project-local .vulpine; stat err = %v", err)
	}
	if sess.WorkDir != cleanAbsPath(workDir) {
		t.Fatalf("session WorkDir = %q, want absolute cleaned workDir %q", sess.WorkDir, cleanAbsPath(workDir))
	}
}

func TestEncodeProjectPathMatchesClaudeStyleWithoutHash(t *testing.T) {
	got := encodeProjectPath("/Users/xiaoming/code/vulpine-go")
	want := "-Users-xiaoming-code-vulpine-go"
	if got != want {
		t.Fatalf("encodeProjectPath() = %q, want %q", got, want)
	}
}

func TestExportedEncodeProjectPathMatchesUnexported(t *testing.T) {
	samples := []string{
		"/Users/xiaoming/code/vulpine-go",
		"/tmp/work",
		"C:\\Users\\dev\\proj",
		"",
		".",
		"relative/path",
	}
	for _, p := range samples {
		if got, want := EncodeProjectPath(p), encodeProjectPath(p); got != want {
			t.Fatalf("EncodeProjectPath(%q) = %q, want %q", p, got, want)
		}
	}
	if got, want := EncodeProjectPath("/Users/xiaoming/code/vulpine-go"), "-Users-xiaoming-code-vulpine-go"; got != want {
		t.Fatalf("EncodeProjectPath() = %q, want %q", got, want)
	}
}

func TestFileStoreOpenAndLatest(t *testing.T) {
	workDir := t.TempDir()
	store := NewFileStoreWithHome(workDir, t.TempDir())

	first, err := store.Create(CreateOptions{
		Source:  SOURCECLI,
		WorkDir: workDir,
	})
	if err != nil {
		t.Fatalf("Create(first) error = %v", err)
	}
	time.Sleep(time.Millisecond)
	second, err := store.Create(CreateOptions{
		Source:  SOURCEFeishu,
		WorkDir: workDir,
		UserID:  "u1",
		ChatID:  "c1",
	})
	if err != nil {
		t.Fatalf("Create(second) error = %v", err)
	}

	opened, err := store.Open(first.ID)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if opened.ID != first.ID {
		t.Fatalf("Open() ID = %s, want %s", opened.ID, first.ID)
	}

	latest, err := store.Latest(LookupOptions{
		Source: SOURCEFeishu,
		UserID: "u1",
		ChatID: "c1",
	})
	if err != nil {
		t.Fatalf("Latest() error = %v", err)
	}
	if latest.ID != second.ID {
		t.Fatalf("Latest() ID = %s, want %s", latest.ID, second.ID)
	}

	_, err = store.Latest(LookupOptions{Source: SOURCESubagent})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Latest(missing) error = %v, want ErrNotFound", err)
	}
}

func TestFileStoreListFiltersBySource(t *testing.T) {
	workDir := t.TempDir()
	store := NewFileStoreWithHome(workDir, t.TempDir())

	cli, err := store.Create(CreateOptions{
		Source:  SOURCECLI,
		WorkDir: workDir,
	})
	if err != nil {
		t.Fatalf("Create(cli) error = %v", err)
	}
	if _, err := store.Create(CreateOptions{
		Source:  SOURCEFeishu,
		WorkDir: workDir,
		UserID:  "u1",
		ChatID:  "c1",
	}); err != nil {
		t.Fatalf("Create(feishu) error = %v", err)
	}

	sessions, err := store.List(LookupOptions{Source: SOURCECLI})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(sessions) != 1 || sessions[0].ID != cli.ID {
		t.Fatalf("List(SourceCLI) = %#v, want only %s", sessions, cli.ID)
	}
}

func TestFileStoreDoesNotReadLegacyProjectLocalSessions(t *testing.T) {
	workDir := t.TempDir()
	homeDir := t.TempDir()
	store := NewFileStoreWithHome(workDir, homeDir)

	legacyID := "legacy-session"
	legacyRoot := filepath.Join(workDir, ".vulpine", "sessions", legacyID)
	if err := os.MkdirAll(legacyRoot, 0755); err != nil {
		t.Fatalf("MkdirAll(legacyRoot) error = %v", err)
	}
	legacy := &StoredSession{
		ID:        ID(legacyID),
		Source:    SOURCECLI,
		WorkDir:   cleanAbsPath(workDir),
		RootDir:   legacyRoot,
		CreatedAt: time.Now(),
	}
	data, err := json.MarshalIndent(legacy, "", " ")
	if err != nil {
		t.Fatalf("MarshalIndent(legacy) error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(legacyRoot, "session.json"), append(data, '\n'), 0644); err != nil {
		t.Fatalf("WriteFile(legacy session.json) error = %v", err)
	}

	if _, err := store.Open(ID(legacyID)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Open(legacy) error = %v, want ErrNotFound", err)
	}
	if _, err := store.Latest(LookupOptions{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Latest() with only legacy sessions error = %v, want ErrNotFound", err)
	}
	if _, err := os.Stat(filepath.Join(homeDir, ".vulpine", "projects")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("legacy lookup should not create home project dirs; stat err = %v", err)
	}
}

func TestSessionToolResultsDir(t *testing.T) {
	workDir := t.TempDir()
	store := NewFileStoreWithHome(workDir, t.TempDir())
	sess, err := store.Create(CreateOptions{
		Source:  SOURCECLI,
		WorkDir: workDir,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got := sess.ToolResultsDir()
	want := filepath.Join(sess.RootDir, "tool-results")
	if got != want {
		t.Fatalf("ToolResultsDir() = %q, want %q", got, want)
	}
}

func TestCompactStateRoundTrip(t *testing.T) {
	workDir := t.TempDir()
	store := NewFileStoreWithHome(workDir, t.TempDir())
	sess, err := store.Create(CreateOptions{
		Source:  SOURCECLI,
		WorkDir: workDir,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	empty, err := LoadCompactState(sess)
	if err != nil {
		t.Fatalf("LoadCompactState(empty) error = %v", err)
	}
	if empty.CoveredUntilSeq != -1 {
		t.Fatalf("empty CoveredUntilSeq = %d, want -1", empty.CoveredUntilSeq)
	}

	want := &CompactState{
		Summary:         "summary",
		CoveredUntilSeq: 42,
	}
	if err := SaveCompactState(sess, want); err != nil {
		t.Fatalf("SaveCompactState() error = %v", err)
	}

	got, err := LoadCompactState(sess)
	if err != nil {
		t.Fatalf("LoadCompactState(saved) error = %v", err)
	}
	if got.Summary != want.Summary || got.CoveredUntilSeq != want.CoveredUntilSeq {
		t.Fatalf("state = %#v, want %#v", got, want)
	}
	if got.UpdatedAt.IsZero() {
		t.Fatalf("UpdatedAt was not set")
	}
}
