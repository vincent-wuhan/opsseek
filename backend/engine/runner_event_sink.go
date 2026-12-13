package engine

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type runnerSinkFailure struct {
	mu  sync.Mutex
	err error
}

func (f *runnerSinkFailure) record(err error, cancel context.CancelFunc) {
	if err == nil {
		return
	}
	f.mu.Lock()
	if f.err == nil {
		f.err = err
	}
	f.mu.Unlock()
	cancel()
}

func (f *runnerSinkFailure) get() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.err
}

func instrumentRunnerEventSink(request Request, sink EventSink, cancel context.CancelFunc) (EventSink, *runnerSinkFailure) {
	failure := &runnerSinkFailure{}
	if sink == nil {
		return nil, failure
	}
	var eventMu sync.Mutex
	var eventSequence atomic.Int64
	var actionCount atomic.Int64
	executionStartedAt := time.Now()
	return func(event Event) error {
		eventMu.Lock()
		defer eventMu.Unlock()
		if event.ExecutionID == "" {
			event.ExecutionID = request.ExecutionID
		}
		if event.Timestamp.IsZero() {
			event.Timestamp = time.Now().UTC()
		}
		if event.Sequence <= 0 {
			event.Sequence = eventSequence.Add(1)
		} else {
			for {
				current := eventSequence.Load()
				next := event.Sequence
				if next <= current {
					next = current + 1
				}
				if eventSequence.CompareAndSwap(current, next) {
					event.Sequence = next
					break
				}
			}
		}
		if event.Payload == nil {
			event.Payload = make(map[string]any)
		}
		event.Payload["elapsed_ms"] = time.Since(executionStartedAt).Milliseconds()
		if event.Type == "tool.requested" || event.Type == "knowledge.requested" {
			index := actionCount.Add(1)
			event.Payload["action_index"] = index
			event.Payload["action_count"] = index
		} else if strings.HasPrefix(event.Type, "tool.") || strings.HasPrefix(event.Type, "knowledge.") {
			event.Payload["action_count"] = actionCount.Load()
			if sequence, ok := event.Payload["call_sequence"].(int); ok && sequence > 0 {
				event.Payload["action_index"] = sequence
			} else if sequence, ok := event.Payload["call_sequence"].(int64); ok && sequence > 0 {
				event.Payload["action_index"] = sequence
			}
		}
		err := sink(event)
		failure.record(err, cancel)
		return err
	}, failure
}
