package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// executionLifecycle owns the event and evidence bookkeeping shared by one
// Runtime.Execute call. Keeping this state together prevents the execution
// pipeline from coordinating several unrelated locks and closures inline.
type executionLifecycle struct {
	runtime   *Runtime
	ctx       context.Context
	request   *Request
	startedAt time.Time

	originalSink EventSink
	sequence     atomic.Int64
	eventMu      sync.Mutex
	sinkErrMu    sync.Mutex
	sinkErr      error
	evidenceMu   sync.Mutex
	evidenceErr  error
	evidence     []EvidenceReference
}

func newExecutionLifecycle(ctx context.Context, runtime *Runtime, request *Request) *executionLifecycle {
	lifecycle := &executionLifecycle{
		runtime: runtime, ctx: ctx, request: request, startedAt: time.Now(),
		originalSink: request.EventSink,
		evidence:     append([]EvidenceReference(nil), request.EvidenceReferences...),
	}
	lifecycle.ctx = context.WithValue(ctx, delegatedEvidenceContextKey{}, lifecycle.addEvidence)
	request.EventSink = lifecycle.emit
	lifecycle.configureEvidenceSink()
	return lifecycle
}

func (l *executionLifecycle) configureEvidenceSink() {
	if l.request.RequireEvidence && l.request.EvidenceSink == nil {
		if store, ok := l.runtime.store.(EvidenceStore); ok {
			l.request.EvidenceSink = func(ctx context.Context, observation ToolObservation) (string, error) {
				return store.SaveExecutionEvidence(ctx, l.request.ExecutionID, l.request.ScopeID, observation)
			}
		}
	}
	if l.request.EvidenceSink == nil {
		return
	}

	originalSink := l.request.EvidenceSink
	l.request.EvidenceSink = func(ctx context.Context, observation ToolObservation) (string, error) {
		id, err := originalSink(ctx, observation)
		if err == nil && strings.TrimSpace(id) == "" {
			err = errors.New("evidence storage returned no ID")
		}
		if err != nil {
			l.evidenceMu.Lock()
			l.evidenceErr = errors.Join(l.evidenceErr, err)
			l.evidenceMu.Unlock()
			return "", err
		}
		l.addEvidence([]EvidenceReference{evidenceReference(id, observation)})
		return id, l.emit(Event{Type: "evidence.recorded", Status: StatusRunning, Payload: map[string]any{
			"evidence_id": id, "call_id": observation.CallID, "tool": observation.ToolName,
			"call_sequence": observation.CallSequence, "status": observation.Status,
			"partial": observation.Result.Truncated, "error_code": observation.ErrorCode,
			"observation_id": observation.ObservationID,
		}})
	}
}

func (l *executionLifecycle) addEvidence(items []EvidenceReference) {
	l.evidenceMu.Lock()
	l.evidence = append(l.evidence, items...)
	l.evidenceMu.Unlock()
}

func (l *executionLifecycle) evidenceSnapshot() ([]EvidenceReference, error) {
	l.evidenceMu.Lock()
	defer l.evidenceMu.Unlock()
	return append([]EvidenceReference(nil), l.evidence...), l.evidenceErr
}

func (l *executionLifecycle) firstSinkError() error {
	l.sinkErrMu.Lock()
	defer l.sinkErrMu.Unlock()
	return l.sinkErr
}

func (l *executionLifecycle) recordSinkError(err error) {
	if err == nil {
		return
	}
	l.sinkErrMu.Lock()
	if l.sinkErr == nil {
		l.sinkErr = err
	}
	l.sinkErrMu.Unlock()
}

func (l *executionLifecycle) emit(event Event) error {
	l.eventMu.Lock()
	defer l.eventMu.Unlock()

	if event.ExecutionID == "" {
		event.ExecutionID = l.request.ExecutionID
	}
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}
	event.ScopeID, event.ActorID = l.request.ScopeID, l.request.ActorID
	if event.Sequence <= 0 {
		event.Sequence = l.sequence.Add(1)
	} else {
		for {
			current := l.sequence.Load()
			next := event.Sequence
			if next <= current {
				next = current + 1
			}
			if l.sequence.CompareAndSwap(current, next) {
				event.Sequence = next
				break
			}
		}
	}
	if event.Payload == nil {
		event.Payload = make(map[string]any)
	}
	// Runtime owns the execution clock. Always replace a nested runner's
	// relative value so persisted and streamed events share one time base.
	event.Payload["elapsed_ms"] = time.Since(l.startedAt).Milliseconds()
	if l.request.RequireEvidence && event.Payload["error_code"] != "target_coverage_incomplete" &&
		(event.Type == "execution.failed" || event.Type == "execution.cancelled") {
		event.Payload["answer_unverified"] = true
	}

	var persistenceErr error
	if l.runtime.store != nil {
		persistCtx, cancel := context.WithTimeout(context.WithoutCancel(l.ctx), 2*time.Second)
		if err := l.runtime.store.AppendEvent(persistCtx, event); err != nil {
			persistenceErr = fmt.Errorf("persist Engine event: %w", err)
			l.recordSinkError(persistenceErr)
		}
		cancel()
	}
	if persistenceErr != nil || l.originalSink == nil {
		return persistenceErr
	}
	if err := l.originalSink(event); err != nil {
		l.recordSinkError(err)
		return err
	}
	return persistenceErr
}
