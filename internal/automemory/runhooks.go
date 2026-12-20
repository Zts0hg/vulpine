package automemory

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/Zts0hg/vulpine/internal/provider"
	"github.com/Zts0hg/vulpine/internal/schema"
	"github.com/Zts0hg/vulpine/internal/session"
)

// extractionTimeout bounds every extraction pass so a slow or unreachable
// extraction provider cannot hang a caller that drains the launch (notably the
// one-shot CLI). It is a var so tests can shrink it.
var extractionTimeout = 2 * time.Minute

// PerRunHooks tracks memory writes during a run and extracts memories after it ends.
type PerRunHooks struct {
	provider provider.LLMProvider
	store    *Store
	workDir  string
}

// NewPerRunHooks builds hooks bound to a provider, memory store, and working
// directory. The provider is read at fire time; callers that swap the provider
// between runs (e.g. a /model switch) should construct fresh hooks per run.
func NewPerRunHooks(p provider.LLMProvider, store *Store, workDir string) *PerRunHooks {
	return &PerRunHooks{provider: p, store: store, workDir: absWorkDir(workDir)}
}

// NewTracker returns a fresh memory-write tracker for one run, watching both
// memory directories. Its Validator is wired to the store so only writes that
// produce a valid loadable memory set the mutual-exclusion flag.
func (h *PerRunHooks) NewTracker() *Tracker {
	tr := NewTracker(h.workDir, []string{h.store.UserGlobalDir(), h.store.ProjectDir()})
	tr.Validator = h.store.IsLoadableMemoryAt
	return tr
}

// RecordCallback returns an engine.OnToolCalled callback that records successful
// memory-directory writes on the given tracker. It is the success-gated seam
// runners attach so a failed write never sets the mutual-exclusion flag (the
// Middleware interface only inspects calls pre-execution and cannot see results).
// A nil tracker yields a no-op callback.
func (h *PerRunHooks) RecordCallback(tracker *Tracker) func(schema.ToolCall, schema.ToolResult) {
	return func(call schema.ToolCall, result schema.ToolResult) {
		if tracker != nil {
			tracker.MarkSuccess(call, result)
		}
	}
}

// FireTracked registers extraction on the provided WaitGroup so
// a short-lived runner (e.g. the one-shot CLI) can Wait for extraction to finish
// before the process exits, preventing the detached goroutine from being killed
// mid-call. The wait is bounded by extractionTimeout. Item-scoped runtimes may
// instead use FireTrackedContext to link cancellation to their owner.
func (h *PerRunHooks) FireTracked(wg *sync.WaitGroup, sess *session.StoredSession, runID string, tracker *Tracker) {
	h.FireTrackedContext(context.Background(), wg, sess, runID, tracker)
}

// FireTrackedContext tracks extraction while linking it to the lifecycle
// owned by the caller. The extraction timeout remains an independent ceiling.
func (h *PerRunHooks) FireTrackedContext(parent context.Context, wg *sync.WaitGroup, sess *session.StoredSession, runID string, tracker *Tracker) {
	if parent == nil {
		parent = context.Background()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		h.fireWithContext(parent, sess, runID, tracker)
	}()
}

func (h *PerRunHooks) fireWithContext(parent context.Context, sess *session.StoredSession, runID string, tracker *Tracker) {
	ctx, cancel := context.WithTimeout(parent, extractionTimeout)
	defer cancel()
	h.RunExtraction(ctx, sess, runID, tracker)
}

// RunExtraction is the synchronous extraction core: it loads just the completed
// run's messages (by run ID) and runs the isolated Extractor under ctx. Filtering
// by run ID is timing-independent, so a delayed extraction never picks up a
// later run's messages. Extractor.Run recovers its own panics.
func (h *PerRunHooks) RunExtraction(ctx context.Context, sess *session.StoredSession, runID string, tracker *Tracker) {
	records, err := session.NewMessageLog(sess).LoadRecords()
	if err != nil {
		log.Printf("[automemory] extraction skipped: failed to load run messages: %v", err)
		return
	}
	var messages []schema.Message
	for _, record := range records {
		if record.RunID != session.RunID(runID) || record.IsMeta || record.IsCompactSummary || record.IsVisibleInTranscriptOnly {
			continue
		}
		/* Preserve the origin on the extraction copy. A worker can supply
		 * arbitrary display text, and older slash expansions have only the
		 * separate display form to distinguish them from direct input. */
		m := record.Message
		if m.Role == schema.RoleUser && m.ToolCallID == "" {
			m.Untrusted = generatedPrompt(m.Content, record.DisplayContent, m.Untrusted)
		}
		messages = append(messages, m)
	}
	if err := NewExtractor(h.provider, h.store, h.workDir).Run(ctx, messages, tracker); err != nil {
		log.Printf("[automemory] extraction error (swallowed): %v", err)
	}
}
