package session

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Zts0hg/vulpine/internal/schema"
)

const (
	// MessageKindNormal is a regular model-visible conversation message.
	MessageKindNormal = "normal"
)

// MessageRecord is one line in messages.jsonl. It stores raw model-visible
// messages at session scope so future runs can continue from original context.
type MessageRecord struct {
	Seq            int64          `json:"seq"`
	RunID          RunID          `json:"run_id"`
	Time           time.Time      `json:"time"`
	Kind           string         `json:"kind,omitempty"`
	Message        schema.Message `json:"message"`
	DisplayContent string         `json:"display_content,omitempty"`

	IsMeta                    bool `json:"is_meta,omitempty"`
	IsCompactSummary          bool `json:"is_compact_summary,omitempty"`
	IsVisibleInTranscriptOnly bool `json:"is_visible_in_transcript_only,omitempty"`
}

// HumanContent returns the user-facing text for this record. It preserves the
// model-visible message content for old records and for messages that do not
// need a separate display form.
func (r MessageRecord) HumanContent() string {
	if strings.TrimSpace(r.DisplayContent) != "" {
		return r.DisplayContent
	}
	return r.Message.Content
}

// SavedToolResults returns the leading assistant request's recorded results
// in call order, including results without IDs. A later run's first user
// message is never a result of an interrupted request.
func SavedToolResults(records []MessageRecord) []MessageRecord {
	if len(records) == 0 || records[0].Message.Role != schema.RoleAssistant {
		return nil
	}
	request := &records[0]
	n := 0
	for _, call := range request.Message.ToolCalls {
		if n+1 >= len(records) {
			break
		}
		r := &records[n+1]
		if r.RunID != request.RunID || r.Message.Role != schema.RoleUser || r.Message.ToolCallID != call.ID {
			break
		}
		n++
	}
	return records[1 : 1+n]
}

// MessageLog manages a session's raw model-visible message history.
type MessageLog struct {
	path      string
	source    Source
	mu        sync.Mutex
	nextSeq   int64
	seqLoaded bool
}

// NewMessageLog creates a MessageLog for the provided session.
func NewMessageLog(s *StoredSession) *MessageLog {
	return &MessageLog{path: s.MessagesPath(), source: s.Source}
}

/* LoadMessageRecords reads persisted conversation records for a runtime consumer. */
func (s *FileStore) LoadMessageRecords(storedSession *StoredSession) ([]MessageRecord, error) {
	if err := storedSession.checkServiceHistory(); err != nil {
		return nil, err
	}
	return NewMessageLog(storedSession).LoadRecords()
}

/* AppendMessage persists and returns one runtime-authorized model-visible message record. */
func (s *FileStore) AppendMessage(storedSession *StoredSession, runID RunID, msg schema.Message, displayContent string) (MessageRecord, error) {
	if err := storedSession.checkServiceHistory(); err != nil {
		return MessageRecord{}, err
	}
	r, err := NewMessageLog(storedSession).appendMessageRecord(runID, MessageKindNormal, msg, displayContent)
	if err != nil {
		return MessageRecord{}, err
	}
	return r, storedSession.saveServiceHistory()
}

/* TruncateMessagesBefore removes the selected record and every later record. */
func (s *FileStore) TruncateMessagesBefore(storedSession *StoredSession, seq int64) error {
	if err := storedSession.checkServiceHistory(); err != nil {
		return err
	}
	if err := NewMessageLog(storedSession).TruncateBeforeSeq(seq); err != nil {
		return err
	}
	return storedSession.saveServiceHistory()
}

// Append records a normal model-visible message for a run and returns its
// assigned sequence number.
func (l *MessageLog) Append(runID RunID, msg schema.Message) (int64, error) {
	return l.AppendKind(runID, MessageKindNormal, msg)
}

// AppendWithDisplay records a normal model-visible message with an optional
// human-facing display form.
func (l *MessageLog) AppendWithDisplay(runID RunID, msg schema.Message, displayContent string) (int64, error) {
	return l.appendRecord(runID, MessageKindNormal, msg, displayContent)
}

// AppendKind records a model-visible message with a specific kind and returns
// its assigned sequence number.
func (l *MessageLog) AppendKind(runID RunID, kind string, msg schema.Message) (int64, error) {
	return l.appendRecord(runID, kind, msg, "")
}

func (l *MessageLog) appendRecord(runID RunID, kind string, msg schema.Message, displayContent string) (int64, error) {
	record, err := l.appendMessageRecord(runID, kind, msg, displayContent)
	return record.Seq, err
}

func (l *MessageLog) appendMessageRecord(runID RunID, kind string, msg schema.Message, displayContent string) (MessageRecord, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	msg = schema.NormalizeMessage(msg)
	if err := l.ensureSeqLoaded(); err != nil {
		return MessageRecord{}, err
	}
	seq := l.nextSeq
	l.nextSeq++

	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return MessageRecord{}, fmt.Errorf("打开消息日志失败: %w", err)
	}
	defer f.Close()

	record := MessageRecord{
		Seq:            seq,
		RunID:          runID,
		Time:           time.Now(),
		Kind:           kind,
		Message:        msg,
		DisplayContent: strings.TrimSpace(displayContent),
	}
	line, err := json.Marshal(record)
	if err != nil {
		return MessageRecord{}, fmt.Errorf("序列化消息日志失败: %w", err)
	}
	if _, err := f.Write(append(line, '\n')); err != nil {
		return MessageRecord{}, fmt.Errorf("写入消息日志失败: %w", err)
	}
	return record, nil
}

// NextSeq returns the sequence number that will be assigned to the next
// appended message without mutating the log.
func (l *MessageLog) NextSeq() (int64, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if err := l.ensureSeqLoaded(); err != nil {
		return 0, err
	}
	return l.nextSeq, nil
}

// TruncateBeforeSeq removes the selected message and all records after it.
// The next append reuses seq so a restored prompt can be submitted again.
func (l *MessageLog) TruncateBeforeSeq(seq int64) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	records, err := l.LoadRecords()
	if err != nil {
		return err
	}
	f, err := os.OpenFile(l.path+".tmp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("打开临时消息日志失败: %w", err)
	}
	writeErr := func() error {
		defer f.Close()
		for _, record := range records {
			if record.Seq >= seq {
				continue
			}
			line, err := json.Marshal(record)
			if err != nil {
				return fmt.Errorf("序列化消息日志失败: %w", err)
			}
			if _, err := f.Write(append(line, '\n')); err != nil {
				return fmt.Errorf("写入消息日志失败: %w", err)
			}
		}
		return nil
	}()
	if writeErr != nil {
		_ = os.Remove(l.path + ".tmp")
		return writeErr
	}
	if err := os.Rename(l.path+".tmp", l.path); err != nil {
		_ = os.Remove(l.path + ".tmp")
		return fmt.Errorf("替换消息日志失败: %w", err)
	}
	l.nextSeq = seq
	l.seqLoaded = true
	return nil
}

// LoadRecords reads all message records in chronological order.
func (l *MessageLog) LoadRecords() ([]MessageRecord, error) {
	f, err := os.Open(l.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("打开消息日志失败: %w", err)
	}
	defer f.Close()

	var records []MessageRecord
	scanner := bufio.NewScanner(f)
	maxRecordSize := 10 << 20
	if l.source == SOURCEService {
		/* Service handoff must read every record the writer accepts, including
		messages expanded by JSON escaping. The scanner grows on demand. */
		maxRecordSize = math.MaxInt
		scanner.Split(scanServiceRecord)
	}
	scanner.Buffer(make([]byte, 0, 64<<10), maxRecordSize)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var record MessageRecord
		if err := json.Unmarshal(line, &record); err != nil {
			return nil, fmt.Errorf("解析消息日志失败: %w", err)
		}
		records = append(records, record)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("读取消息日志失败: %w", err)
	}
	return records, nil
}

/*
scanServiceRecord requires the separator written by appendMessageRecord.
ScanLines alone accepts a complete JSON object at EOF without a newline,
which would join that object to the next append.
*/
func scanServiceRecord(data []byte, atEOF bool) (int, []byte, error) {
	advance, line, err := bufio.ScanLines(data, atEOF)
	if atEOF && advance > 0 && data[advance-1] != '\n' {
		return 0, nil, errors.New("服务消息日志末条记录缺少换行符，请恢复完整日志后重试")
	}
	return advance, line, err
}

// LoadMessages reads model-visible messages in chronological order.
func (l *MessageLog) LoadMessages() ([]schema.Message, error) {
	records, err := l.LoadRecords()
	if err != nil {
		return nil, err
	}
	messages := make([]schema.Message, 0, len(records))
	for _, record := range records {
		messages = append(messages, record.Message)
	}
	return messages, nil
}

// LoadMessagesForRun returns only the messages belonging to the given run ID.
// It is timing-independent, so a post-run consumer (e.g. the extraction hook)
// never picks up a later run's messages even if it reads the log after the next
// run has started appending.
func (l *MessageLog) LoadMessagesForRun(runID RunID) ([]schema.Message, error) {
	records, err := l.LoadRecords()
	if err != nil {
		return nil, err
	}
	messages := make([]schema.Message, 0)
	for _, record := range records {
		if record.RunID == runID {
			messages = append(messages, record.Message)
		}
	}
	return messages, nil
}

func (l *MessageLog) ensureSeqLoaded() error {
	/* Service history can be restored between calls on the same handle. */
	if l.seqLoaded && l.source != SOURCEService {
		return nil
	}
	records, err := l.LoadRecords()
	if err != nil {
		return err
	}
	var maxSeq int64
	for _, record := range records {
		if record.Seq >= maxSeq {
			maxSeq = record.Seq + 1
		}
	}
	l.nextSeq = maxSeq
	l.seqLoaded = true
	return nil
}
